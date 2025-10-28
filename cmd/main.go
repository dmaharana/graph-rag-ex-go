package main

import (
	"context"
	"graph-rag-ex/internal/config"
	"graph-rag-ex/internal/storage"
	"graph-rag-ex/internal/utils"
	"log"
	"os"
	"os/signal"
	"runtime"
	"syscall"
	"time"
)

func main() {
	// Load configuration
	cfg := config.DefaultConfig()
	if configPath := os.Getenv("CONFIG_PATH"); configPath != "" {
		var err error
		cfg, err = config.LoadConfig(configPath)
		if err != nil {
			log.Fatalf("Failed to load config: %v", err)
		}
	}

	// Initialize memory manager for large file processing
	memoryLimit := cfg.Storage.MaxMemory
	if memoryLimit <= 0 {
		memoryLimit = utils.GetAvailableMemory()
	}
	memoryManager := utils.NewMemoryManager(memoryLimit)
	defer memoryManager.Close()

	log.Printf("Memory manager initialized with limit: %d bytes (%.2f MB)",
		memoryLimit, float64(memoryLimit)/(1024*1024))

	// Initialize storage with memory monitoring
	repoFactory, err := storage.NewBadgerRepositoryFactory(cfg.Storage.Path)
	if err != nil {
		log.Fatalf("Failed to initialize storage: %v", err)
	}
	defer repoFactory.Close()

	// Initialize services with memory tracking
	docRepo := repoFactory.Documents()
	chunkRepo := repoFactory.Chunks()
	graphRepo := repoFactory.Graph()

	// Start memory monitoring goroutine
	go monitorMemoryUsage(memoryManager, cfg.Server.MetricsInterval)

	// Create context with cancellation
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Set up signal handling for graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-sigChan
		log.Println("Shutting down gracefully...")
		cancel()
		os.Exit(0)
	}()

	log.Printf("Graph RAG application started on %s:%d", cfg.Server.Host, cfg.Server.Port)
	log.Printf("Storage path: %s", cfg.Storage.Path)
	log.Printf("LLM provider: %s", cfg.LLM.Provider)
	log.Printf("Memory limit: %.2f MB", float64(memoryLimit)/(1024*1024))

	// Keep the application running
	<-ctx.Done()
}

// monitorMemoryUsage monitors and logs memory usage periodically
func monitorMemoryUsage(memoryManager *utils.MemoryManager, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for range ticker.C {
		metrics := memoryManager.GetMetrics()
		log.Printf("Memory usage: current=%.2f MB, peak=%.2f MB, limit=%.2f MB",
			float64(metrics.CurrentUsage)/(1024*1024),
			float64(metrics.PeakUsage)/(1024*1024),
			float64(memoryManager.GetAvailableMemory()+metrics.CurrentUsage)/(1024*1024))

		// Trigger garbage collection if memory usage is high
		if metrics.CurrentUsage > metrics.PeakUsage*8/10 {
			log.Printf("High memory usage detected (%.2f%%), triggering GC",
				float64(metrics.CurrentUsage)/float64(metrics.PeakUsage)*100)
			runtime.GC()
		}
	}
}
