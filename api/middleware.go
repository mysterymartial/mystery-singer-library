package api

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"log"
	"net"
	"net/http"
	"os"
	"runtime/debug"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/mystery-singer/sui-walrus-seal-0g-signer/core"
)

// Middleware type
type Middleware func(http.Handler) http.Handler

// Chain chains multiple middlewares
func Chain(middlewares ...Middleware) Middleware {
	return func(next http.Handler) http.Handler {
		for i := len(middlewares) - 1; i >= 0; i-- {
			next = middlewares[i](next)
		}
		return next
	}
}

// RecoveryMiddleware recovers from panics and returns a 500 error
func RecoveryMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				// Log the panic with stack trace
				core.Error("Panic recovered", map[string]interface{}{
					"error":   err,
					"path":    r.URL.Path,
					"method":  r.Method,
					"stack":   string(debug.Stack()),
					"request_id": getRequestID(r),
				})
				
				// Return 500 error without exposing internal details
				writeAPIError(w, http.StatusInternalServerError, "internal_error", 
					"an internal error occurred", getRequestID(r))
			}
		}()
		next.ServeHTTP(w, r)
	})
}

// LoggingMiddleware logs HTTP requests with structured logging support
func LoggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		
		// Create response writer wrapper
		rw := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}
		
		next.ServeHTTP(rw, r)
		
		duration := time.Since(start)
		requestID := getRequestID(r)
		
		// Use structured logging if available, fallback to traditional
		core.Info("HTTP request", map[string]interface{}{
			"method":      r.Method,
			"path":        r.URL.Path,
			"status":      rw.statusCode,
			"duration_ms": duration.Milliseconds(),
			"remote_ip":   clientIP(r),
			"request_id":  requestID,
			"user_agent":  r.UserAgent(),
		})
	})
}

type ctxKey string

const requestIDKey ctxKey = "request_id"

func getRequestID(r *http.Request) string {
	if v, ok := r.Context().Value(requestIDKey).(string); ok {
		return v
	}
	return ""
}

// RequestIDMiddleware ensures every request has an ID (also returned in X-Request-Id header).
func RequestIDMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rid := r.Header.Get("X-Request-Id")
		if rid == "" {
			var b [16]byte
			_, _ = rand.Read(b[:])
			rid = hex.EncodeToString(b[:])
		}
		ctx := context.WithValue(r.Context(), requestIDKey, rid)
		w.Header().Set("X-Request-Id", rid)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// MaxBodyBytesMiddleware limits request body size to prevent OOM.
func MaxBodyBytesMiddleware(maxBytes int64) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if maxBytes > 0 && (r.Method == http.MethodPost || r.Method == http.MethodPut || r.Method == http.MethodPatch) {
				r.Body = http.MaxBytesReader(w, r.Body, maxBytes)
			}
			next.ServeHTTP(w, r)
		})
	}
}

// TimeoutMiddleware sets a per-request timeout via context.
func TimeoutMiddleware(d time.Duration) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if d <= 0 {
				next.ServeHTTP(w, r)
				return
			}
			ctx, cancel := context.WithTimeout(r.Context(), d)
			defer cancel()
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// constantTimeCompare performs a constant-time comparison of two strings
// to prevent timing attacks on API key validation
func constantTimeCompare(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	return hmac.Equal([]byte(a), []byte(b))
}

// APIKeyAuthMiddleware enforces X-API-Key or Authorization: Bearer.
// If API_KEY env var is empty, auth is disabled (backwards compatible).
// Uses constant-time comparison to prevent timing attacks.
func APIKeyAuthMiddleware(next http.Handler) http.Handler {
	required := strings.TrimSpace(os.Getenv("API_KEY"))
	if required == "" {
		return next
	}
	// Hash the required key once for constant-time comparison
	requiredHash := sha256.Sum256([]byte(required))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key := strings.TrimSpace(r.Header.Get("X-API-Key"))
		if key == "" {
			auth := strings.TrimSpace(r.Header.Get("Authorization"))
			if strings.HasPrefix(strings.ToLower(auth), "bearer ") {
				key = strings.TrimSpace(auth[7:])
			}
		}
		if key == "" {
			writeAPIError(w, http.StatusUnauthorized, "unauthorized", "missing or invalid API key", getRequestID(r))
			return
		}
		// Constant-time comparison using HMAC
		keyHash := sha256.Sum256([]byte(key))
		if !hmac.Equal(requiredHash[:], keyHash[:]) {
			writeAPIError(w, http.StatusUnauthorized, "unauthorized", "missing or invalid API key", getRequestID(r))
			return
		}
		next.ServeHTTP(w, r)
	})
}

// AuditMiddleware writes a structured log entry for request/response.
func AuditMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rw := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}
		next.ServeHTTP(rw, r)
		log.Printf("audit request_id=%s method=%s path=%s status=%d duration_ms=%d remote_ip=%s",
			getRequestID(r), r.Method, r.URL.Path, rw.statusCode, time.Since(start).Milliseconds(), clientIP(r))
	})
}

func clientIP(r *http.Request) string {
	xff := r.Header.Get("X-Forwarded-For")
	if xff != "" {
		parts := strings.Split(xff, ",")
		if len(parts) > 0 {
			return strings.TrimSpace(parts[0])
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err == nil && host != "" {
		return host
	}
	return r.RemoteAddr
}

// RateLimitMiddleware applies a simple per-IP token bucket. Disabled if RATE_LIMIT_RPS is 0.
func RateLimitMiddleware(next http.Handler) http.Handler {
	rps, _ := strconv.ParseFloat(strings.TrimSpace(os.Getenv("RATE_LIMIT_RPS")), 64)
	burst, _ := strconv.Atoi(strings.TrimSpace(os.Getenv("RATE_LIMIT_BURST")))
	if rps <= 0 {
		return next
	}
	if burst <= 0 {
		burst = 10
	}
	rl := newIPRateLimiter(rps, float64(burst))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip := clientIP(r)
		if !rl.allow(ip) {
			writeAPIError(w, http.StatusTooManyRequests, "rate_limited", "too many requests", getRequestID(r))
			return
		}
		next.ServeHTTP(w, r)
	})
}

type ipRateLimiter struct {
	mu     sync.Mutex
	rate   float64
	burst  float64
	buckets map[string]*tokenBucket
}

type tokenBucket struct {
	tokens float64
	last   time.Time
}

func newIPRateLimiter(rate, burst float64) *ipRateLimiter {
	return &ipRateLimiter{rate: rate, burst: burst, buckets: make(map[string]*tokenBucket)}
}

func (l *ipRateLimiter) allow(key string) bool {
	now := time.Now()
	l.mu.Lock()
	defer l.mu.Unlock()
	b, ok := l.buckets[key]
	if !ok {
		l.buckets[key] = &tokenBucket{tokens: l.burst - 1, last: now}
		return true
	}
	elapsed := now.Sub(b.last).Seconds()
	b.last = now
	b.tokens = b.tokens + elapsed*l.rate
	if b.tokens > l.burst {
		b.tokens = l.burst
	}
	if b.tokens < 1 {
		return false
	}
	b.tokens -= 1
	return true
}

// CORSMiddleware adds CORS headers with configurable origin
func CORSMiddleware(next http.Handler) http.Handler {
	allowedOrigin := strings.TrimSpace(os.Getenv("CORS_ORIGIN"))
	if allowedOrigin == "" {
		allowedOrigin = "*" // Default to allow all (backwards compatible)
	}
	
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", allowedOrigin)
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-API-Key, X-Request-Id")
		w.Header().Set("Access-Control-Max-Age", "86400") // 24 hours
		
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}
		
		next.ServeHTTP(w, r)
	})
}

// SecurityHeadersMiddleware adds security headers
func SecurityHeadersMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Prevent clickjacking
		w.Header().Set("X-Frame-Options", "DENY")
		// Prevent MIME type sniffing
		w.Header().Set("X-Content-Type-Options", "nosniff")
		// XSS protection
		w.Header().Set("X-XSS-Protection", "1; mode=block")
		// Referrer policy
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		
		// HSTS (only if HTTPS is detected or explicitly enabled)
		if r.TLS != nil || os.Getenv("FORCE_HSTS") == "true" {
			w.Header().Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		}
		
		// Content Security Policy (can be customized via env var)
		csp := os.Getenv("CSP_HEADER")
		if csp == "" {
			csp = "default-src 'self'; script-src 'none'; object-src 'none';"
		}
		w.Header().Set("Content-Security-Policy", csp)
		
		next.ServeHTTP(w, r)
	})
}

// responseWriter wraps http.ResponseWriter to capture status code
type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}








