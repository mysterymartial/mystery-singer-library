package core

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	// TransactionsTotal is a counter for total transactions
	TransactionsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "signer_transactions_total",
			Help: "Total number of transactions processed",
		},
		[]string{"chain", "method"},
	)

	// TransactionDuration is a histogram for transaction duration
	TransactionDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "signer_transaction_duration_seconds",
			Help:    "Transaction processing duration in seconds",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"chain", "method"},
	)

	// ErrorsTotal is a counter for total errors
	ErrorsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "signer_errors_total",
			Help: "Total number of errors",
		},
		[]string{"chain", "method", "error_type"},
	)

	// RateLimitHits is a counter for rate limit hits
	RateLimitHits = promauto.NewCounter(
		prometheus.CounterOpts{
			Name: "signer_rate_limit_hits_total",
			Help: "Total number of rate limit hits",
		},
	)

	// KeystoreOperations is a counter for keystore operations
	KeystoreOperations = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "signer_keystore_operations_total",
			Help: "Total number of keystore operations",
		},
		[]string{"operation"},
	)
)

// RecordTransaction records a transaction metric
func RecordTransaction(chain, method string, duration float64) {
	TransactionsTotal.WithLabelValues(chain, method).Inc()
	TransactionDuration.WithLabelValues(chain, method).Observe(duration)
}

// RecordError records an error metric
func RecordError(chain, method, errorType string) {
	ErrorsTotal.WithLabelValues(chain, method, errorType).Inc()
}

// RecordRateLimitHit records a rate limit hit
func RecordRateLimitHit() {
	RateLimitHits.Inc()
}

// RecordKeystoreOperation records a keystore operation
func RecordKeystoreOperation(operation string) {
	KeystoreOperations.WithLabelValues(operation).Inc()
}



