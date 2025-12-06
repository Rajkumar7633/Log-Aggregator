package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"log-aggregator/internal/api"
	"log-aggregator/internal/core"
	"log-aggregator/internal/storage"
)

func main() {
	// Get worker count from environment
	workerCount := 5
	if envWorkers := os.Getenv("WORKERS"); envWorkers != "" {
		if w, err := strconv.Atoi(envWorkers); err == nil && w > 0 {
			workerCount = w
		}
	}

	port := "8080"
	if envPort := os.Getenv("PORT"); envPort != "" {
		port = envPort
	}

	// Create components
	processor := core.NewProcessor(workerCount)
	stats := core.NewStats()
	fileWriter := storage.NewFileWriter("metrics.json")

	// Start processor
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	processor.Start(ctx, stats)

	// Start periodic file writer (every 30 seconds)
	go func() {
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				if err := fileWriter.Write(stats.GetSnapshot()); err != nil {
					log.Printf("Error writing metrics: %v", err)
				}
			case <-ctx.Done():
				return
			}
		}
	}()

	// Start background cleanup goroutine (prune stats every hour)
	go func() {
		ticker := time.NewTicker(1 * time.Hour)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				stats.PruneInactiveServices(1 * time.Hour)
				log.Println("Cleaned up inactive services")
			case <-ctx.Done():
				return
			}
		}
	}()

	// Setup HTTP server
	router := api.NewRouter(processor, stats)
	server := &http.Server{
		Addr:    ":" + port,
		Handler: router,
	}

	// Graceful shutdown
	go func() {
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
		<-sigChan

		log.Println("Shutting down gracefully...")

		shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer shutdownCancel()

		if err := server.Shutdown(shutdownCtx); err != nil {
			log.Printf("Server shutdown error: %v", err)
		}

		cancel()         // Stop processor
		processor.Wait() // Wait for workers to finish

		// Final metrics write
		if err := fileWriter.Write(stats.GetSnapshot()); err != nil {
			log.Printf("Error writing final metrics: %v", err)
		}
	}()

	// Start server
	fmt.Printf("Log Aggregator started on port %s with %d workers\n", port, workerCount)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("Server error: %v", err)
	}
}
