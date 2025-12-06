package core

import (
	"sync"
	"time"
)

// Stats maintains aggregated statistics
type Stats struct {
	mu            sync.RWMutex
	totalLogs     int
	perService    map[string]int
	perLevel      map[string]int
	lastTimestamp map[string]time.Time
	lastUpdated   time.Time
}

// NewStats creates a new Stats instance
func NewStats() *Stats {
	return &Stats{
		perService:    make(map[string]int),
		perLevel:      make(map[string]int),
		lastTimestamp: make(map[string]time.Time),
		lastUpdated:   time.Now(),
	}
}

// RecordLog records a log entry in statistics
func (s *Stats) RecordLog(log *LogEntry) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.totalLogs++
	s.perService[log.Service]++
	s.perLevel[log.Level]++

	// Update last timestamp for service
	if lastTime, exists := s.lastTimestamp[log.Service]; !exists || log.Timestamp.After(lastTime) {
		s.lastTimestamp[log.Service] = log.Timestamp
	}

	s.lastUpdated = time.Now()
}

// Snapshot represents a point-in-time view of statistics
type Snapshot struct {
	TotalLogs   int            `json:"total_logs"`
	PerService  map[string]int `json:"per_service"`
	PerLevel    map[string]int `json:"per_level"`
	LastUpdated string         `json:"last_updated"`
}

// GetSnapshot returns a snapshot of current statistics
func (s *Stats) GetSnapshot() Snapshot {
	s.mu.RLock()
	defer s.mu.RUnlock()

	// Deep copy maps
	perService := make(map[string]int, len(s.perService))
	for k, v := range s.perService {
		perService[k] = v
	}

	perLevel := make(map[string]int, len(s.perLevel))
	for k, v := range s.perLevel {
		perLevel[k] = v
	}

	return Snapshot{
		TotalLogs:   s.totalLogs,
		PerService:  perService,
		PerLevel:    perLevel,
		LastUpdated: s.lastUpdated.Format(time.RFC3339),
	}
}

// GetFilteredStats returns statistics for a specific service
func (s *Stats) GetFilteredStats(service string) map[string]interface{} {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make(map[string]interface{})

	if service != "" {
		result["service"] = service
		result["log_count"] = s.perService[service]
		if lastTime, exists := s.lastTimestamp[service]; exists {
			result["last_timestamp"] = lastTime.Format(time.RFC3339)
		}
	} else {
		result["total_logs"] = s.totalLogs
		result["per_service"] = s.perService
		result["per_level"] = s.perLevel
	}

	return result
}

// PruneInactiveServices removes services that haven't received logs in the specified duration
func (s *Stats) PruneInactiveServices(maxAge time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now()
	cutoff := now.Add(-maxAge)

	// Remove services that haven't been active
	for service, lastTime := range s.lastTimestamp {
		if lastTime.Before(cutoff) {
			// Remove service from all maps
			delete(s.perService, service)
			delete(s.lastTimestamp, service)
		}
	}
}
