package core

import (
	"testing"
)

func TestLogEntry_Validate(t *testing.T) {
	tests := []struct {
		name    string
		entry   LogEntry
		wantErr bool
	}{
		{
			name: "valid log entry",
			entry: LogEntry{
				Service: "payments",
				Level:   "error",
				Message: "payment failed",
			},
			wantErr: false,
		},
		{
			name: "missing service",
			entry: LogEntry{
				Level:   "error",
				Message: "payment failed",
			},
			wantErr: true,
		},
		{
			name: "missing level",
			entry: LogEntry{
				Service: "payments",
				Message: "payment failed",
			},
			wantErr: true,
		},
		{
			name: "missing message",
			entry: LogEntry{
				Service: "payments",
				Level:   "error",
			},
			wantErr: true,
		},
		{
			name: "invalid level",
			entry: LogEntry{
				Service: "payments",
				Level:   "debug",
				Message: "payment failed",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.entry.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
			if err == nil && tt.entry.Timestamp.IsZero() {
				t.Error("Validate() should set timestamp if not provided")
			}
		})
	}
}

func TestParseLogEntry(t *testing.T) {
	tests := []struct {
		name    string
		data    string
		wantErr bool
	}{
		{
			name:    "valid JSON",
			data:    `{"service":"payments","level":"error","message":"payment failed","timestamp":"2025-12-05T11:30:00Z"}`,
			wantErr: false,
		},
		{
			name:    "invalid JSON",
			data:    `{invalid}`,
			wantErr: true,
		},
		{
			name:    "missing required field",
			data:    `{"service":"payments","message":"payment failed"}`,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ParseLogEntry([]byte(tt.data))
			if (err != nil) != tt.wantErr {
				t.Errorf("ParseLogEntry() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
