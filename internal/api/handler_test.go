package api

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"log-aggregator/internal/core"
)

func TestHandler_HandleLogs(t *testing.T) {
	processor := core.NewProcessor(2)
	stats := core.NewStats()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	processor.Start(ctx, stats)

	handler := NewHandler(processor, stats)

	tests := []struct {
		name       string
		method     string
		body       string
		wantStatus int
	}{
		{
			name:       "valid log entry",
			method:     http.MethodPost,
			body:       `{"service":"payments","level":"error","message":"payment failed","timestamp":"2025-12-05T11:30:00Z"}`,
			wantStatus: http.StatusAccepted,
		},
		{
			name:       "invalid JSON",
			method:     http.MethodPost,
			body:       `{invalid}`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "missing field",
			method:     http.MethodPost,
			body:       `{"service":"payments"}`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "wrong method",
			method:     http.MethodGet,
			body:       ``,
			wantStatus: http.StatusMethodNotAllowed,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, "/logs", bytes.NewBufferString(tt.body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			handler.HandleLogs(w, req)

			if w.Code != tt.wantStatus {
				t.Errorf("Expected status %d, got %d", tt.wantStatus, w.Code)
			}
		})
	}
}

func TestHandler_HandleStats(t *testing.T) {
	processor := core.NewProcessor(2)
	stats := core.NewStats()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	processor.Start(ctx, stats)

	// Add some test data
	log := &core.LogEntry{
		Service:   "payments",
		Level:     "error",
		Message:   "test",
		Timestamp: time.Now(),
	}
	stats.RecordLog(log)

	handler := NewHandler(processor, stats)

	tests := []struct {
		name       string
		method     string
		query      string
		wantStatus int
	}{
		{
			name:       "get all stats",
			method:     http.MethodGet,
			query:      "",
			wantStatus: http.StatusOK,
		},
		{
			name:       "filter by service",
			method:     http.MethodGet,
			query:      "?service=payments",
			wantStatus: http.StatusOK,
		},
		{
			name:       "wrong method",
			method:     http.MethodPost,
			query:      "",
			wantStatus: http.StatusMethodNotAllowed,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, "/stats"+tt.query, nil)
			w := httptest.NewRecorder()

			handler.HandleStats(w, req)

			if w.Code != tt.wantStatus {
				t.Errorf("Expected status %d, got %d", tt.wantStatus, w.Code)
			}

			if tt.wantStatus == http.StatusOK {
				var response map[string]interface{}
				if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
					t.Errorf("Failed to decode response: %v", err)
				}
			}
		})
	}
}

func TestHandler_HandleMetrics(t *testing.T) {
	processor := core.NewProcessor(2)
	stats := core.NewStats()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	processor.Start(ctx, stats)

	handler := NewHandler(processor, stats)

	tests := []struct {
		name       string
		method     string
		wantStatus int
	}{
		{
			name:       "get metrics",
			method:     http.MethodGet,
			wantStatus: http.StatusOK,
		},
		{
			name:       "wrong method",
			method:     http.MethodPost,
			wantStatus: http.StatusMethodNotAllowed,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, "/metrics", nil)
			w := httptest.NewRecorder()

			handler.HandleMetrics(w, req)

			if w.Code != tt.wantStatus {
				t.Errorf("Expected status %d, got %d", tt.wantStatus, w.Code)
			}

			if tt.wantStatus == http.StatusOK {
				var response map[string]interface{}
				if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
					t.Errorf("Failed to decode response: %v", err)
				}

				// Verify response structure
				if _, ok := response["app_metrics"]; !ok {
					t.Error("Response missing app_metrics")
				}
				if _, ok := response["runtime"]; !ok {
					t.Error("Response missing runtime")
				}
			}
		})
	}
}

func TestHandler_HandleHealth(t *testing.T) {
	processor := core.NewProcessor(2)
	stats := core.NewStats()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	processor.Start(ctx, stats)

	handler := NewHandler(processor, stats)

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	w := httptest.NewRecorder()

	handler.HandleHealth(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, w.Code)
	}

	var response map[string]string
	if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
		t.Errorf("Failed to decode response: %v", err)
	}

	if response["status"] != "healthy" {
		t.Errorf("Expected status 'healthy', got %s", response["status"])
	}
}
