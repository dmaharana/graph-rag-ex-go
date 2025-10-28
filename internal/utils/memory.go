package utils

import (
	"runtime"
	"sync"
	"time"
)

// MemoryManager provides memory management for large file processing
type MemoryManager struct {
	maxMemory      int64
	currentMemory  int64
	mu             sync.RWMutex
	metrics        MemoryMetrics
	cleanupTicker  *time.Ticker
	cleanupStop    chan struct{}
}

// MemoryMetrics tracks memory usage
type MemoryMetrics struct {
	TotalAllocated int64 `json:"totalAllocated"`
	CurrentUsage   int64 `json:"currentUsage"`
	PeakUsage      int64 `json:"peakUsage"`
	GCCount        uint32 `json:"gcCount"`
	LastGCTime     time.Time `json:"lastGCTime"`
}

// NewMemoryManager creates a new memory manager
func NewMemoryManager(maxMemory int64) *MemoryManager {
	mm := &MemoryManager{
		maxMemory:     maxMemory,
		cleanupStop:   make(chan struct{}),
	}

	// Initialize metrics with current memory stats
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	mm.metrics = MemoryMetrics{
		TotalAllocated: 0,
		CurrentUsage:   int64(m.Alloc),
		PeakUsage:      int64(m.Alloc),
		GCCount:        m.NumGC,
		LastGCTime:     time.Now(),
	}

	// Start periodic cleanup
	mm.cleanupTicker = time.NewTicker(30 * time.Second)
	go mm.cleanupWorker()

	return mm
}

// cleanupWorker performs periodic memory cleanup
func (mm *MemoryManager) cleanupWorker() {
	for {
		select {
		case <-mm.cleanupStop:
			return
		case <-mm.cleanupTicker.C:
			mm.performCleanup()
		}
	}
}

// performCleanup performs garbage collection and memory cleanup
func (mm *MemoryManager) performCleanup() {
	mm.mu.Lock()
	defer mm.mu.Unlock()

	// Force garbage collection
	runtime.GC()

	// Update metrics
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	mm.metrics.GCCount = m.NumGC
	mm.metrics.LastGCTime = time.Now()
	mm.metrics.CurrentUsage = int64(m.Alloc)
}

// RegisterAllocation registers a memory allocation
func (mm *MemoryManager) RegisterAllocation(size int64) error {
	mm.mu.Lock()
	defer mm.mu.Unlock()

	if mm.currentMemory+size > mm.maxMemory {
		return ErrMemoryLimitExceeded{
			Current: mm.currentMemory,
			Max:     mm.maxMemory,
			Attempt: size,
		}
	}

	mm.currentMemory += size
	if mm.currentMemory > mm.metrics.PeakUsage {
		mm.metrics.PeakUsage = mm.currentMemory
	}
	mm.metrics.TotalAllocated += size
	mm.metrics.CurrentUsage = mm.currentMemory

	return nil
}

// RegisterDeallocation registers a memory deallocation
func (mm *MemoryManager) RegisterDeallocation(size int64) {
	mm.mu.Lock()
	defer mm.mu.Unlock()

	mm.currentMemory -= size
	if mm.currentMemory < 0 {
		mm.currentMemory = 0
	}
	mm.metrics.CurrentUsage = mm.currentMemory
}

// GetMetrics returns current memory metrics
func (mm *MemoryManager) GetMetrics() MemoryMetrics {
	mm.mu.RLock()
	defer mm.mu.RUnlock()

	return mm.metrics
}

// GetAvailableMemory returns available memory
func (mm *MemoryManager) GetAvailableMemory() int64 {
	mm.mu.RLock()
	defer mm.mu.RUnlock()

	return mm.maxMemory - mm.currentMemory
}

// Close stops the memory manager
func (mm *MemoryManager) Close() {
	close(mm.cleanupStop)
	mm.cleanupTicker.Stop()
}

// ErrMemoryLimitExceeded is returned when memory limit is exceeded
type ErrMemoryLimitExceeded struct {
	Current int64
	Max     int64
	Attempt int64
}

func (e ErrMemoryLimitExceeded) Error() string {
	return "memory limit exceeded: current=%d, max=%d, attempt=%d"
}

// AdaptiveChunker provides adaptive chunking based on available memory
type AdaptiveChunker struct {
	memoryManager *MemoryManager
	baseChunkSize int
	minChunkSize  int
	maxChunkSize  int
}

// NewAdaptiveChunker creates a new adaptive chunker
func NewAdaptiveChunker(memoryManager *MemoryManager, baseChunkSize int) *AdaptiveChunker {
	return &AdaptiveChunker{
		memoryManager: memoryManager,
		baseChunkSize: baseChunkSize,
		minChunkSize:  1024,  // 1KB minimum
		maxChunkSize:  1024 * 1024, // 1MB maximum
	}
}

// GetOptimalChunkSize calculates optimal chunk size based on available memory
func (ac *AdaptiveChunker) GetOptimalChunkSize(totalSize int64) int {
	availableMemory := ac.memoryManager.GetAvailableMemory()

	// Calculate chunk size based on available memory
	// Use 80% of available memory for chunking
	optimalSize := int(availableMemory * 8 / 10)

	// Ensure chunk size is within bounds
	if optimalSize < ac.minChunkSize {
		optimalSize = ac.minChunkSize
	}
	if optimalSize > ac.maxChunkSize {
		optimalSize = ac.maxChunkSize
	}

	// For very large files, limit chunk size to avoid excessive memory usage
	if totalSize > 100*1024*1024 { // 100MB
		maxFileSizeBased := int(totalSize / 100) // Use 1% of file size
		if optimalSize > maxFileSizeBased {
			optimalSize = maxFileSizeBased
		}
	}

	return optimalSize
}

// StreamProcessor provides memory-efficient streaming for large data processing
type StreamProcessor struct {
	chunkSize   int
	buffer      []byte
	processor   func([]byte) error
	memoryLimit int64
	memoryUsed  int64
	mu          sync.Mutex
}

// NewStreamProcessor creates a new stream processor
func NewStreamProcessor(chunkSize int, processor func([]byte) error, memoryLimit int64) *StreamProcessor {
	return &StreamProcessor{
		chunkSize:   chunkSize,
		processor:   processor,
		memoryLimit: memoryLimit,
		buffer:      make([]byte, 0, chunkSize),
	}
}

// Process processes data in streaming fashion
func (sp *StreamProcessor) Process(data []byte) error {
	sp.mu.Lock()
	defer sp.mu.Unlock()

	// Check memory limits
	if int64(len(data)) > sp.memoryLimit {
		return ErrMemoryLimitExceeded{
			Current: sp.memoryUsed,
			Max:     sp.memoryLimit,
			Attempt: int64(len(data)),
		}
	}

	// Process data in chunks
	for i := 0; i < len(data); i += sp.chunkSize {
		end := i + sp.chunkSize
		if end > len(data) {
			end = len(data)
		}

		chunk := data[i:end]

		// Update memory usage
		sp.memoryUsed += int64(len(chunk))

		// Process chunk
		if err := sp.processor(chunk); err != nil {
			return err
		}

		// Reset memory usage after processing
		sp.memoryUsed -= int64(len(chunk))
	}

	return nil
}

// GetMemoryUsage returns current memory usage
func (sp *StreamProcessor) GetMemoryUsage() int64 {
	sp.mu.Lock()
	defer sp.mu.Unlock()
	return sp.memoryUsed
}