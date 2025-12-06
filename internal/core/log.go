package core

import (
	"encoding/json"
	"fmt"
	"time"
)

// LogEntry represents a log event
type LogEntry struct {
	Service   string    `json:"service"`
	Level     string    `json:"level"`
	Message   string    `json:"message"`
	Timestamp time.Time `json:"timestamp"`
}

// Validate checks if the log entry is valid
func (l *LogEntry) Validate() error {
	if l.Service == "" {
		return fmt.Errorf("service field is required")
	}
	if l.Level == "" {
		return fmt.Errorf("level field is required")
	}
	if l.Message == "" {
		return fmt.Errorf("message field is required")
	}
	
	// Validate level
	validLevels := map[string]bool{
		"info":  true,
		"warn":  true,
		"error": true,
	}
	if !validLevels[l.Level] {
		return fmt.Errorf("invalid level: must be info, warn, or error")
	}
	
	// Set timestamp if not provided
	if l.Timestamp.IsZero() {
		l.Timestamp = time.Now()
	}
	
	return nil
}

// ParseLogEntry parses JSON data into a LogEntry
func ParseLogEntry(data []byte) (*LogEntry, error) {
	var entry LogEntry
	if err := json.Unmarshal(data, &entry); err != nil {
		return nil, fmt.Errorf("invalid JSON: %w", err)
	}
	
	if err := entry.Validate(); err != nil {
		return nil, err
	}
	
	return &entry, nil
}