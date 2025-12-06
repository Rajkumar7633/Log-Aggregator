package core

import (
	"sync"
	"testing"
	"time"
)

func TestStats_RecordLog(t *testing.T) {
	stats := NewStats()
	
	log1 := &LogEntry{
		Service:   "payments",
		Level:     "error",
		Message:   "payment failed",
		Timestamp: time.Now(),
	}
	
	log2 := &LogEntry{
		Service:   "users",
		Level:     "info",
		Message:   "user login",
		Timestamp: time.Now(),
	}
	
	stats.RecordLog(log1)
	stats.RecordLog(log2)
	stats.RecordLog(log1)
	
	snapshot := stats.GetSnapshot()
	
	if snapshot.TotalLogs != 3 {
		t.Errorf("Expected 3 total logs, got %d", snapshot.TotalLogs)
	}
	
	if snapshot.PerService["payments"] != 2 {
		t.Errorf("Expected 2 payments logs, got %d", snapshot.PerService["payments"])
	}
	
	if snapshot.PerLevel["error"] != 2 {
		t.Errorf("Expected 2 error logs, got %d", snapshot.PerLevel["error"])
	}
}

func TestStats_ConcurrentAccess(t *testing.T) {
	stats := NewStats()
	var wg sync.WaitGroup
	
	// Simulate concurrent log recording
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			log := &LogEntry{
				Service:   "test-service",
				Level:     "info",
				Message:   "test message",
				Timestamp: time.Now(),
			}
			stats.RecordLog(log)
		}(i)
	}
	
	wg.Wait()
	
	snapshot := stats.GetSnapshot()
	if snapshot.TotalLogs != 100 {
		t.Errorf("Expected 100 total logs, got %d", snapshot.TotalLogs)
	}
}

func TestStats_GetFilteredStats(t *testing.T) {
	stats := NewStats()
	
	log1 := &LogEntry{
		Service:   "payments",
		Level:     "error",
		Message:   "payment failed",
		Timestamp: time.Now(),
	}
	
	stats.RecordLog(log1)
	
	filtered := stats.GetFilteredStats("payments")
	
	if filtered["service"] != "payments" {
		t.Error("Expected service to be payments")
	}
	
	if filtered["log_count"] != 1 {
		t.Error("Expected log count to be 1")
	}
}

func TestStats_PruneInactiveServices(t *testing.T) {
	stats := NewStats()
	
	// Add logs with different timestamps
	oldLog := &LogEntry{
		Service:   "old-service",
		Level:     "info",
		Message:   "old message",
		Timestamp: time.Now().Add(-2 * time.Hour), // 2 hours ago
	}
	
	recentLog := &LogEntry{
		Service:   "recent-service",
		Level:     "info",
		Message:   "recent message",
		Timestamp: time.Now().Add(-30 * time.Minute), // 30 minutes ago
	}
	
	stats.RecordLog(oldLog)
	stats.RecordLog(recentLog)
	
	// Verify both services exist
	snapshot := stats.GetSnapshot()
	if snapshot.PerService["old-service"] != 1 {
		t.Error("Expected old-service to exist")
	}
	if snapshot.PerService["recent-service"] != 1 {
		t.Error("Expected recent-service to exist")
	}
	
	// Prune services inactive for more than 1 hour
	stats.PruneInactiveServices(1 * time.Hour)
	
	// Verify old-service is removed but recent-service remains
	snapshot = stats.GetSnapshot()
	if _, exists := snapshot.PerService["old-service"]; exists {
		t.Error("Expected old-service to be pruned")
	}
	if snapshot.PerService["recent-service"] != 1 {
		t.Error("Expected recent-service to remain")
	}
}