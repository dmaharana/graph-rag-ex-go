package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"os"

	"graph-rag-ex/internal/extractors"
	"graph-rag-ex/internal/llm"
	"graph-rag-ex/internal/models"
	"graph-rag-ex/internal/storage"
	"graph-rag-ex/internal/utils"
)

// Example demonstrating memory-optimized large file processing
func main() {
	// Initialize memory manager with 1GB limit
	memoryManager := utils.NewMemoryManager(1024 * 1024 * 1024)
	defer memoryManager.Close()

	// Initialize components
	store, err := storage.NewBadgerStorage("./data")
	if err != nil {
		log.Fatalf("Failed to initialize storage: %v", err)
	}
	defer store.Close()

	llmService, err := llm.NewLLMService(&models.LLMConfig{
		Provider: "openai",
		APIKey:   "your-api-key",
	})
	if err != nil {
		log.Fatalf("Failed to initialize LLM service: %v", err)
	}

	registry := extractors.NewExtractorRegistry()
	registry.SetMemoryLimit(1024 * 1024 * 1024) // 1GB limit

	// Example 1: Process large text file with streaming
	fmt.Println("Processing large text file with streaming...")
	err = processLargeTextFile("./large_document.txt", registry, memoryManager)
	if err != nil {
		log.Printf("Failed to process large text file: %v", err)
	}

	// Example 2: Process file with adaptive chunking
	fmt.Println("Processing file with adaptive chunking...")
	err = processWithAdaptiveChunking("./large_document.pdf", registry, memoryManager)
	if err != nil {
		log.Printf("Failed to process with adaptive chunking: %v", err)
	}

	// Example 3: Batch embedding generation for large text arrays
	fmt.Println("Generating embeddings with batching...")
	err = generateEmbeddingsWithBatching(llmService, memoryManager)
	if err != nil {
		log.Printf("Failed to generate embeddings: %v", err)
	}

	// Example 4: Stream processing for real-time data
	fmt.Println("Processing stream data...")
	err = processStreamData(os.Stdin, memoryManager)
	if err != nil {
		log.Printf("Failed to process stream data: %v", err)
	}

	// Print final memory metrics
	metrics := memoryManager.GetMetrics()
	fmt.Printf("Final memory metrics:\n")
	fmt.Printf("  Current usage: %.2f MB\n", float64(metrics.CurrentUsage)/(1024*1024))
	fmt.Printf("  Peak usage: %.2f MB\n", float64(metrics.PeakUsage)/(1024*1024))
}

// processLargeTextFile demonstrates streaming processing of large text files
func processLargeTextFile(filePath string, registry extractors.ExtractorRegistry, memoryManager *utils.MemoryManager) error {
	file, err := os.Open(filePath)
	if err != nil {
		return fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	// Use streaming extraction for large files
	chunks, err := registry.ExtractStreaming(context.Background(), file, filePath, 1024*1024) // 1MB chunks
	if err != nil {
		return fmt.Errorf("failed to extract document: %w", err)
	}

	// Process chunks one by one to avoid memory buildup
	for chunk := range chunks {
		if chunk.Error != nil {
			return fmt.Errorf("error processing chunk: %w", chunk.Error)
		}

		// Process chunk (e.g., generate embeddings, store in database)
		if err := processChunk(chunk, memoryManager); err != nil {
			return fmt.Errorf("failed to process chunk: %w", err)
		}

		// Periodic garbage collection for very large files
		if chunk.ChunkNumber%100 == 0 {
			fmt.Printf("Processed %d chunks, triggering GC...\n", chunk.ChunkNumber)
			runtime.GC()
		}
	}

	return nil
}

// processWithAdaptiveChunking demonstrates adaptive chunking based on available memory
func processWithAdaptiveChunking(filePath string, registry extractors.ExtractorRegistry, memoryManager *utils.MemoryManager) error {
	file, err := os.Open(filePath)
	if err != nil {
		return fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	fileInfo, err := file.Stat()
	if err != nil {
		return fmt.Errorf("failed to get file info: %w", err)
	}

	// Create adaptive chunker
	adaptiveChunker := utils.NewAdaptiveChunker(memoryManager, 64*1024) // 64KB base chunk size
	optimalChunkSize := adaptiveChunker.GetOptimalChunkSize(fileInfo.Size())

	fmt.Printf("Processing file with adaptive chunk size: %d bytes\n", optimalChunkSize)

	// Process with optimal chunk size
	chunks, err := registry.ExtractStreaming(context.Background(), file, filePath, optimalChunkSize)
	if err != nil {
		return fmt.Errorf("failed to extract document: %w", err)
	}

	for chunk := range chunks {
		if chunk.Error != nil {
			return fmt.Errorf("error processing chunk: %w", chunk.Error)
		}

		if err := processChunk(chunk, memoryManager); err != nil {
			return fmt.Errorf("failed to process chunk: %w", err)
		}
	}

	return nil
}

// generateEmbeddingsWithBatching demonstrates batched embedding generation
func generateEmbeddingsWithBatching(llmService llm.LLMService, memoryManager *utils.MemoryManager) error {
	// Simulate large text array
	largeTextArray := make([]string, 10000)
	for i := range largeTextArray {
		largeTextArray[i] = fmt.Sprintf("Document text chunk %d with some content", i)
	}

	// Use streaming batch processing
	batchResponses, err := llmService.GenerateEmbeddingsBatch(context.Background(), &llm.EmbeddingRequest{
		Texts:     largeTextArray,
		Model:     "text-embedding-ada-002",
		BatchSize: 100, // Process 100 items at a time
	})
	if err != nil {
		return fmt.Errorf("failed to generate embeddings: %w", err)
	}

	// Process responses as they arrive
	for response := range batchResponses {
		if response.Error != nil {
			return fmt.Errorf("batch processing error: %w", response.Error)
		}

		fmt.Printf("Processed batch %d/%d\n",
			response.BatchInfo.CurrentBatch, response.BatchInfo.TotalBatches)

		// Store embeddings
		for i, embedding := range response.Embeddings {
			// Store embedding with metadata
			fmt.Printf("Stored embedding %d\n", response.BatchInfo.ProcessedItems+i)
		}
	}

	return nil
}

// processStreamData demonstrates real-time stream processing
func processStreamData(reader io.Reader, memoryManager *utils.MemoryManager) error {
	processor := utils.NewStreamProcessor(1024*1024, func(chunk []byte) error {
		// Process each chunk (e.g., analyze sentiment, extract entities)
		fmt.Printf("Processed stream chunk of %d bytes\n", len(chunk))

		// Simulate processing delay
		time.Sleep(10 * time.Millisecond)

		return nil
	}, 256*1024*1024) // 256MB memory limit

	// Read from stdin in chunks
	scanner := bufio.NewScanner(reader)
	scanner.Buffer(make([]byte, 0, 1024*1024), 1024*1024) // 1MB buffer

	for scanner.Scan() {
		chunk := []byte(scanner.Text() + "\n")
		if err := processor.Process(chunk); err != nil {
			return fmt.Errorf("failed to process stream chunk: %w", err)
		}

		// Check memory usage
		if processor.GetMemoryUsage() > 128*1024*1024 { // 128MB threshold
			fmt.Printf("High memory usage: %.2f MB\n",
				float64(processor.GetMemoryUsage())/(1024*1024))
		}
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("error reading from stream: %w", err)
	}

	return nil
}

// processChunk processes a single document chunk
func processChunk(chunk *extractors.ExtractChunk, memoryManager *utils.MemoryManager) error {
	// Register memory allocation for processing
	if err := memoryManager.RegisterAllocation(int64(len(chunk.Text))); err != nil {
		return fmt.Errorf("memory limit exceeded: %w", err)
	}
	defer memoryManager.RegisterDeallocation(int64(len(chunk.Text)))

	// Simulate chunk processing (generate embeddings, store in database, etc.)
	fmt.Printf("Processing chunk %d: %d bytes\n", chunk.ChunkNumber, len(chunk.Text))

	// Simulate processing time
	time.Sleep(1 * time.Millisecond)

	return nil
}