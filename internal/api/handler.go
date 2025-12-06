package api

import (
	"encoding/json"
	"expvar"
	"io"
	"log"
	"net/http"
	"runtime"

	"log-aggregator/internal/core"
)

// Handler handles HTTP requests
type Handler struct {
	processor *core.Processor
	stats     *core.Stats
}

// NewHandler creates a new handler
func NewHandler(processor *core.Processor, stats *core.Stats) *Handler {
	return &Handler{
		processor: processor,
		stats:     stats,
	}
}

// HandleLogs handles POST /logs requests
func (h *Handler) HandleLogs(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Read body
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Failed to read request body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	// Parse log entry
	logEntry, err := core.ParseLogEntry(body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Submit to processor
	h.processor.Submit(logEntry)

	// Respond
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	json.NewEncoder(w).Encode(map[string]string{
		"status": "accepted",
	})
}

// HandleStats handles GET /stats requests
func (h *Handler) HandleStats(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Check for service filter
	service := r.URL.Query().Get("service")

	var response interface{}
	if service != "" {
		response = h.stats.GetFilteredStats(service)
	} else {
		response = h.stats.GetSnapshot()
	}

	// Respond
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("Error encoding response: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
}

// HandleHealth handles GET /health requests
func (h *Handler) HandleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status": "healthy",
	})
}

// HandleMetrics handles GET /metrics requests with Go runtime stats
func (h *Handler) HandleMetrics(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	// Get current stats snapshot
	snapshot := h.stats.GetSnapshot()

	// Get Go runtime stats
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	// Create response with both app metrics and Go runtime stats
	response := map[string]interface{}{
		"app_metrics": snapshot,
		"runtime": map[string]interface{}{
			"goroutines":     runtime.NumGoroutine(),
			"num_cpu":        runtime.NumCPU(),
			"memory_alloc":   m.Alloc,
			"memory_total":   m.TotalAlloc,
			"memory_sys":     m.Sys,
			"gc_runs":        m.NumGC,
			"gc_pause_total": m.PauseTotalNs,
		},
		"expvar": func() map[string]interface{} {
			result := make(map[string]interface{})
			expvar.Do(func(kv expvar.KeyValue) {
				result[kv.Key] = kv.Value.String()
			})
			return result
		}(),
	}

	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("Error encoding metrics response: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
}
