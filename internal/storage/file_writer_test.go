package storage

import (
	"encoding/json"
	"os"
	"testing"
	"time"

	"log-aggregator/internal/core"
)

func TestFileWriter_Write(t *testing.T) {
	filename := "test_metrics.json"
	defer os.Remove(filename) // Clean up

	writer := NewFileWriter(filename)

	snapshot := core.Snapshot{
		TotalLogs: 100,
		PerService: map[string]int{
			"payments": 50,
			"users":    50,
		},
		PerLevel: map[string]int{
			"info":  60,
			"error": 40,
		},
		LastUpdated: time.Now().Format(time.RFC3339),
	}

	err := writer.Write(snapshot)
	if err != nil {
		t.Fatalf("Write() error = %v, want nil", err)
	}

	// Verify file was created
	if _, err := os.Stat(filename); os.IsNotExist(err) {
		t.Fatal("File was not created")
	}

	// Verify file contents
	data, err := os.ReadFile(filename)
	if err != nil {
		t.Fatalf("Failed to read file: %v", err)
	}

	var readSnapshot core.Snapshot
	if err := json.Unmarshal(data, &readSnapshot); err != nil {
		t.Fatalf("Failed to unmarshal file contents: %v", err)
	}

	if readSnapshot.TotalLogs != snapshot.TotalLogs {
		t.Errorf("TotalLogs = %d, want %d", readSnapshot.TotalLogs, snapshot.TotalLogs)
	}

	if readSnapshot.PerService["payments"] != snapshot.PerService["payments"] {
		t.Errorf("PerService[payments] = %d, want %d", readSnapshot.PerService["payments"], snapshot.PerService["payments"])
	}
}

func TestFileWriter_ConcurrentWrite(t *testing.T) {
	filename := "test_concurrent_metrics.json"
	defer os.Remove(filename)

	writer := NewFileWriter(filename)

	// Test concurrent writes
	done := make(chan bool, 10)
	for i := 0; i < 10; i++ {
		go func(id int) {
			snapshot := core.Snapshot{
				TotalLogs: id,
				PerService: map[string]int{
					"service": id,
				},
				PerLevel: map[string]int{
					"info": id,
				},
				LastUpdated: time.Now().Format(time.RFC3339),
			}
			err := writer.Write(snapshot)
			if err != nil {
				t.Errorf("Concurrent write error: %v", err)
			}
			done <- true
		}(i)
	}

	// Wait for all writes
	for i := 0; i < 10; i++ {
		<-done
	}

	// Verify file exists and is valid JSON
	data, err := os.ReadFile(filename)
	if err != nil {
		t.Fatalf("Failed to read file: %v", err)
	}

	var snapshot core.Snapshot
	if err := json.Unmarshal(data, &snapshot); err != nil {
		t.Fatalf("File contains invalid JSON: %v", err)
	}
}
