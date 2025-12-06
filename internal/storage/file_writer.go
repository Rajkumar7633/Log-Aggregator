package storage

import (
	"encoding/json"
	"os"
	"sync"

	"log-aggregator/internal/core"
)

// FileWriter writes metrics to a file
type FileWriter struct {
	filename string
	mu       sync.Mutex
}

// NewFileWriter creates a new file writer
func NewFileWriter(filename string) *FileWriter {
	return &FileWriter{
		filename: filename,
	}
}

// Write writes a snapshot to the file
func (fw *FileWriter) Write(snapshot core.Snapshot) error {
	fw.mu.Lock()
	defer fw.mu.Unlock()

	data, err := json.MarshalIndent(snapshot, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(fw.filename, data, 0644)
}