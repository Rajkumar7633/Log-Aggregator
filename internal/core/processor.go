package core

import (
	"context"
	"sync"
)

// Processor handles concurrent log processing
type Processor struct {
	logChannel chan *LogEntry
	workers    int
	wg         sync.WaitGroup
	once       sync.Once
}

// NewProcessor creates a new processor with specified worker count
func NewProcessor(workers int) *Processor {
	return &Processor{
		logChannel: make(chan *LogEntry, 1000), // Buffered channel
		workers:    workers,
	}
}

// Start begins processing logs with worker pool
func (p *Processor) Start(ctx context.Context, stats *Stats) {
	for i := 0; i < p.workers; i++ {
		p.wg.Add(1)
		go p.worker(ctx, stats, i)
	}
}

// worker processes logs from the channel
func (p *Processor) worker(ctx context.Context, stats *Stats, id int) {
	defer p.wg.Done()

	for {
		select {
		case <-ctx.Done():
			// Process remaining logs before exit
			for {
				select {
				case log, ok := <-p.logChannel:
					if !ok {
						// Channel closed, exit
						return
					}
					if log != nil {
						stats.RecordLog(log)
					}
				default:
					// No more logs in buffer
					return
				}
			}
		case log, ok := <-p.logChannel:
			if !ok {
				// Channel closed
				return
			}
			if log != nil {
				stats.RecordLog(log)
			}
		}
	}
}

// Submit adds a log entry to the processing queue
func (p *Processor) Submit(log *LogEntry) {
	p.logChannel <- log
}

// Wait waits for all workers to finish
func (p *Processor) Wait() {
	p.once.Do(func() {
		close(p.logChannel)
	})
	p.wg.Wait()
}
