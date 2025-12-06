package api

import (
	"log"
	"net/http"
	"time"

	"log-aggregator/internal/core"
)

// NewRouter creates a new HTTP router
func NewRouter(processor *core.Processor, stats *core.Stats) http.Handler {
	handler := NewHandler(processor, stats)

	mux := http.NewServeMux()

	mux.HandleFunc("/logs", handler.HandleLogs)
	mux.HandleFunc("/stats", handler.HandleStats)
	mux.HandleFunc("/health", handler.HandleHealth)
	mux.HandleFunc("/metrics", handler.HandleMetrics)

	// Add logging middleware
	return loggingMiddleware(mux)
}

// loggingMiddleware logs HTTP requests
func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// Create response writer wrapper to capture status code
		wrapped := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}

		next.ServeHTTP(wrapped, r)

		log.Printf("%s %s %d %v", r.Method, r.URL.Path, wrapped.statusCode, time.Since(start))
	})
}

type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}
