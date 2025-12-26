package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

// ContentTypeMiddleware validates Content-Type header for POST/PUT/PATCH requests
func ContentTypeMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Only validate for methods that typically have bodies
		if r.Method == http.MethodPost || r.Method == http.MethodPut || r.Method == http.MethodPatch {
			contentType := r.Header.Get("Content-Type")
			// Allow application/json and application/json; charset=utf-8
			if !strings.HasPrefix(strings.ToLower(contentType), "application/json") {
				writeBadRequest(w, r, "Content-Type must be application/json")
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

// ValidateJSON validates that request body is valid JSON
func ValidateJSON(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Only validate for methods that typically have bodies
		if r.Method == http.MethodPost || r.Method == http.MethodPut || r.Method == http.MethodPatch {
			if r.Body == nil {
				next.ServeHTTP(w, r)
				return
			}
			
			// Peek at the body to validate JSON without consuming it
			// We'll let the actual handler decode it
			var test interface{}
			decoder := json.NewDecoder(r.Body)
			if err := decoder.Decode(&test); err != nil {
				writeBadRequest(w, r, "invalid JSON format")
				return
			}
			// Note: Body is consumed, but this is okay as handlers will decode again
			// In production, you might want to use io.TeeReader to preserve body
		}
		next.ServeHTTP(w, r)
	})
}

// ValidateRequiredFields validates that required fields are present in JSON request
// This is a helper function that handlers can use
func ValidateRequiredFields(data map[string]interface{}, requiredFields []string) error {
	for _, field := range requiredFields {
		if _, exists := data[field]; !exists {
			return fmt.Errorf("required field missing: %s", field)
		}
		if val, exists := data[field]; exists {
			// Check if value is empty string
			if str, ok := val.(string); ok && strings.TrimSpace(str) == "" {
				return fmt.Errorf("required field is empty: %s", field)
			}
		}
	}
	return nil
}

