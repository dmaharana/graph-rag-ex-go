package utils

import (
	"errors"
	"os"
	"strings"
	"testing"
)

func TestMemoryManager_BasicFunctionality(t *testing.T) {
	memoryManager := NewMemoryManager(1024 * 1024) // 1MB limit
	defer memoryManager.Close()

	// Test initial state - Memory manager initializes with current system memory
	metrics := memoryManager.GetMetrics()
	initialUsage := metrics.CurrentUsage

	// Test allocation within limits
	err := memoryManager.RegisterAllocation(512 * 1024) // 512KB
	if err != nil {
		t.Errorf("Unexpected error during allocation: %v", err)
	}

	metrics = memoryManager.GetMetrics()
	if metrics.CurrentUsage <= initialUsage {
		t.Errorf("Expected usage to increase after allocation, got %d (initial: %d)", metrics.CurrentUsage, initialUsage)
	}

	// Test deallocation
	memoryManager.RegisterDeallocation(256 * 1024) // 256KB
	metrics = memoryManager.GetMetrics()
	if metrics.CurrentUsage >= initialUsage + 512*1024 {
		t.Errorf("Expected usage to decrease after deallocation, got %d", metrics.CurrentUsage)
	}

	// Test allocation exceeding limits
	err = memoryManager.RegisterAllocation(1024 * 1024) // 1MB more than available
	if err == nil {
		t.Error("Expected error for exceeding memory limit")
	}

	// Test deallocation (should not cause negative usage)
	memoryManager.RegisterDeallocation(1024 * 1024) // More than allocated
	metrics = memoryManager.GetMetrics()
	if metrics.CurrentUsage < 0 {
		t.Errorf("Expected usage to never be negative, got %d", metrics.CurrentUsage)
	}
}

func TestMemoryManager_ErrorHandling(t *testing.T) {
	memoryManager := NewMemoryManager(100)
	defer memoryManager.Close()

	err := memoryManager.RegisterAllocation(150)
	if err == nil {
		t.Error("Expected error for exceeding memory limit")
	}

	var memErr ErrMemoryLimitExceeded
	if !errors.As(err, &memErr) {
		t.Errorf("Expected ErrMemoryLimitExceeded, got %T", err)
	}
}

func TestAdaptiveChunker_GetOptimalChunkSize(t *testing.T) {
	memoryManager := NewMemoryManager(10 * 1024 * 1024) // 10MB
	defer memoryManager.Close()

	chunker := NewAdaptiveChunker(memoryManager, 1024*1024) // 1MB base

	// Test with small file
	chunkSize := chunker.GetOptimalChunkSize(1024 * 1024) // 1MB file
	if chunkSize < chunker.minChunkSize || chunkSize > chunker.maxChunkSize {
		t.Errorf("Chunk size out of bounds: %d", chunkSize)
	}

	// Test with large file
	chunkSize = chunker.GetOptimalChunkSize(100 * 1024 * 1024) // 100MB file
	if chunkSize > 1024*1024 { // Should be limited to 1MB for large files
		t.Errorf("Chunk size too large for big file: %d", chunkSize)
	}
}

func TestStreamProcessor_Process(t *testing.T) {
	var results []string
	processor := NewStreamProcessor(1024, func(data []byte) error {
		results = append(results, string(data))
		return nil
	}, 2048)

	// Test with data within limits
	data := []byte(strings.Repeat("a", 1500))
	err := processor.Process(data)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}

	if len(results) != 2 {
		t.Errorf("Expected 2 chunks, got %d", len(results))
	}

	// Test with data exceeding limits
	processor2 := NewStreamProcessor(1024, func(data []byte) error {
		return nil
	}, 100)

	err = processor2.Process([]byte(strings.Repeat("a", 200)))
	if err == nil {
		t.Error("Expected error for exceeding memory limit")
	}
}

func TestStreamReader_ReadChunks(t *testing.T) {
	reader := strings.NewReader(strings.Repeat("test", 1000))
	streamReader := NewStreamReader(reader, 1024)

	var chunks []string
	err := streamReader.ReadChunks(func(chunk []byte) error {
		chunks = append(chunks, string(chunk))
		return nil
	})

	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}

	if len(chunks) == 0 {
		t.Error("No chunks were read")
	}
}

func TestStreamReader_ReadLines(t *testing.T) {
	content := strings.Repeat("line\n", 100)
	reader := strings.NewReader(content)
	streamReader := NewStreamReader(reader, 64)

	var lines []string
	err := streamReader.ReadLines(func(line string) error {
		lines = append(lines, line)
		return nil
	})

	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}

	if len(lines) != 100 {
		t.Errorf("Expected 100 lines, got %d", len(lines))
	}
}

func TestBufferedReader_ReadAllStreaming(t *testing.T) {
	content := strings.Repeat("data", 1000)
	reader := strings.NewReader(content)

	// Test within limits
	result, err := ReadAllStreaming(reader, 10000)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}

	if len(result) != 4000 {
		t.Errorf("Expected 4000 bytes, got %d", len(result))
	}

	// Test exceeding limits
	reader2 := strings.NewReader(strings.Repeat("data", 1000))
	_, err = ReadAllStreaming(reader2, 1000)
	if err == nil {
		t.Error("Expected error for exceeding limit")
	}
}

func TestProcessLargeTextFile(t *testing.T) {
	content := strings.Repeat("line\n", 100)
	tmpFile := createTempFile(t, content)
	defer os.Remove(tmpFile)

	var lines []string
	err := ProcessLargeTextFile(tmpFile, func(chunk string) error {
		lines = append(lines, strings.Split(chunk, "\n")...)
		return nil
	}, 1000)

	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}

	if len(lines) < 100 {
		t.Errorf("Expected at least 100 lines, got %d", len(lines))
	}
}

func TestChunkTextStreaming(t *testing.T) {
	content := strings.Repeat("word ", 1000)
	reader := strings.NewReader(content)

	chunks, err := ChunkTextStreaming(reader, 100, 10000)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}

	if len(chunks) == 0 {
		t.Error("No chunks were created")
	}
}

// Helper function to create temporary file
func createTempFile(t *testing.T, content string) string {
	tmpFile, err := os.CreateTemp("", "test_*.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer tmpFile.Close()

	if _, err := tmpFile.WriteString(content); err != nil {
		t.Fatal(err)
	}

	return tmpFile.Name()
}