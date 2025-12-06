package core

import (
	"context"
	"testing"
	"time"
)

func TestProcessor_Submit(t *testing.T) {
	processor := NewProcessor(3)
	stats := NewStats()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	processor.Start(ctx, stats)

	// Submit logs
	for i := 0; i < 50; i++ {
		log := &LogEntry{
			Service:   "test-service",
			Level:     "info",
			Message:   "test message",
			Timestamp: time.Now(),
		}
		processor.Submit(log)
	}

	// Give time for processing
	time.Sleep(200 * time.Millisecond)

	cancel()

	// Wait for workers with timeout
	done := make(chan bool)
	go func() {
		processor.Wait()
		done <- true
	}()

	select {
	case <-done:
		// Workers finished
	case <-time.After(5 * time.Second):
		t.Fatal("Processor.Wait() timed out")
	}

	snapshot := stats.GetSnapshot()
	if snapshot.TotalLogs != 50 {
		t.Errorf("Expected 50 logs to be processed, got %d", snapshot.TotalLogs)
	}
}

func TestProcessor_GracefulShutdown(t *testing.T) {
	processor := NewProcessor(2)
	stats := NewStats()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	processor.Start(ctx, stats)

	// Submit logs
	for i := 0; i < 20; i++ {
		log := &LogEntry{
			Service:   "test",
			Level:     "info",
			Message:   "message",
			Timestamp: time.Now(),
		}
		processor.Submit(log)
	}

	// Cancel context
	cancel()

	// Wait for workers with timeout
	done := make(chan bool)
	go func() {
		processor.Wait()
		done <- true
	}()

	select {
	case <-done:
		// Workers finished
	case <-time.After(5 * time.Second):
		t.Fatal("Processor.Wait() timed out")
	}

	// All logs should be processed
	snapshot := stats.GetSnapshot()
	if snapshot.TotalLogs != 20 {
		t.Errorf("Expected all 20 logs to be processed, got %d", snapshot.TotalLogs)
	}
}
