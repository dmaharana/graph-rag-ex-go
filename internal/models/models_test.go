package models

import (
	"fmt"
	"testing"
	"time"
)

func TestDocumentProcessingConfig_Defaults(t *testing.T) {
	cfg := DocumentProcessingConfig{
		MaxFileSize:       100 * 1024 * 1024, // 100MB
		ChunkSize:         500,
		OverlapSize:       50,
		MaxMemoryUsage:    512 * 1024 * 1024, // 512MB
		StreamProcessing:  true,
		BatchSize:         10,
		EnableCompression: true,
	}

	if cfg.MaxFileSize != 100*1024*1024 {
		t.Errorf("Expected MaxFileSize 104857600, got %d", cfg.MaxFileSize)
	}
	if cfg.ChunkSize != 500 {
		t.Errorf("Expected ChunkSize 500, got %d", cfg.ChunkSize)
	}
	if cfg.OverlapSize != 50 {
		t.Errorf("Expected OverlapSize 50, got %d", cfg.OverlapSize)
	}
	if cfg.MaxMemoryUsage != 512*1024*1024 {
		t.Errorf("Expected MaxMemoryUsage 536870912, got %d", cfg.MaxMemoryUsage)
	}
	if !cfg.StreamProcessing {
		t.Error("Expected StreamProcessing to be true")
	}
	if cfg.BatchSize != 10 {
		t.Errorf("Expected BatchSize 10, got %d", cfg.BatchSize)
	}
	if !cfg.EnableCompression {
		t.Error("Expected EnableCompression to be true")
	}
}

func TestProcessingMetrics_Updates(t *testing.T) {
	metrics := ProcessingMetrics{}

	metrics.TotalDocuments = 100
	metrics.TotalChunks = 500
	metrics.TotalMemoryUsed = 1024 * 1024 * 100 // 100MB
	metrics.ProcessingTime = 30 * time.Second
	metrics.MemoryEfficiency = 0.85

	if metrics.TotalDocuments != 100 {
		t.Errorf("Expected TotalDocuments 100, got %d", metrics.TotalDocuments)
	}
	if metrics.TotalChunks != 500 {
		t.Errorf("Expected TotalChunks 500, got %d", metrics.TotalChunks)
	}
	if metrics.TotalMemoryUsed != 1024*1024*100 {
		t.Errorf("Expected TotalMemoryUsed 104857600, got %d", metrics.TotalMemoryUsed)
	}
	if metrics.ProcessingTime != 30*time.Second {
		t.Errorf("Expected ProcessingTime 30s, got %v", metrics.ProcessingTime)
	}
	if metrics.MemoryEfficiency != 0.85 {
		t.Errorf("Expected MemoryEfficiency 0.85, got %f", metrics.MemoryEfficiency)
	}
}

func TestDocumentChunk_Basic(t *testing.T) {
	chunk := DocumentChunk{
		ID:          "chunk_1",
		DocumentID:  "doc_1",
		Content:     "Test content",
		ChunkNumber: 1,
		TotalChunks: 5,
		ByteOffset:  0,
		ByteLength:  12,
	}

	if chunk.ID != "chunk_1" {
		t.Errorf("Expected ID 'chunk_1', got '%s'", chunk.ID)
	}
	if chunk.DocumentID != "doc_1" {
		t.Errorf("Expected DocumentID 'doc_1', got '%s'", chunk.DocumentID)
	}
	if chunk.Content != "Test content" {
		t.Errorf("Expected Content 'Test content', got '%s'", chunk.Content)
	}
	if chunk.ChunkNumber != 1 {
		t.Errorf("Expected ChunkNumber 1, got %d", chunk.ChunkNumber)
	}
	if chunk.TotalChunks != 5 {
		t.Errorf("Expected TotalChunks 5, got %d", chunk.TotalChunks)
	}
	if chunk.ByteOffset != 0 {
		t.Errorf("Expected ByteOffset 0, got %d", chunk.ByteOffset)
	}
	if chunk.ByteLength != 12 {
		t.Errorf("Expected ByteLength 12, got %d", chunk.ByteLength)
	}
}

func TestDocumentChunk_EmptyContent(t *testing.T) {
	chunk := DocumentChunk{
		ID:          "chunk_2",
		DocumentID:  "doc_1",
		Content:     "",
		ChunkNumber: 2,
		TotalChunks: 5,
		ByteOffset:  12,
		ByteLength:  0,
	}

	if chunk.Content != "" {
		t.Errorf("Expected empty content, got '%s'", chunk.Content)
	}
	if chunk.ByteLength != 0 {
		t.Errorf("Expected ByteLength 0, got %d", chunk.ByteLength)
	}
}

func TestDocumentChunk_WithEmbedding(t *testing.T) {
	embedding := []float32{0.1, 0.2, 0.3, 0.4}
	chunk := DocumentChunk{
		ID:          "chunk_3",
		DocumentID:  "doc_1",
		Content:     "Content with embedding",
		Embedding:   embedding,
		ChunkNumber: 3,
		TotalChunks: 5,
		ByteOffset:  24,
		ByteLength:  21,
	}

	if len(chunk.Embedding) != 4 {
		t.Errorf("Expected embedding length 4, got %d", len(chunk.Embedding))
	}
	for i, v := range embedding {
		if chunk.Embedding[i] != v {
			t.Errorf("Expected embedding[%d] %f, got %f", i, v, chunk.Embedding[i])
		}
	}
}

func TestDocumentChunk_WithMetadata(t *testing.T) {
	chunk := DocumentChunk{
		ID:         "chunk_4",
		DocumentID: "doc_1",
		Content:    "Content with metadata",
		Metadata: map[string]string{
			"source": "test",
			"type":   "paragraph",
		},
		ChunkNumber: 4,
		TotalChunks: 5,
		ByteOffset:  45,
		ByteLength:  21,
	}

	if len(chunk.Metadata) != 2 {
		t.Errorf("Expected metadata length 2, got %d", len(chunk.Metadata))
	}
	if chunk.Metadata["source"] != "test" {
		t.Errorf("Expected metadata['source'] 'test', got '%s'", chunk.Metadata["source"])
	}
	if chunk.Metadata["type"] != "paragraph" {
		t.Errorf("Expected metadata['type'] 'paragraph', got '%s'", chunk.Metadata["type"])
	}
}

func TestSearchResult_Basic(t *testing.T) {
	result := SearchResult{
		Node: Node{
			ID:   "node_1",
			Type: "document",
		},
		Chunk: DocumentChunk{
			ID:          "chunk_1",
			DocumentID:  "doc_1",
			Content:     "Test content",
			ChunkNumber: 1,
			TotalChunks: 5,
		},
		Score:   0.95,
		Context: "Relevant context",
	}

	if result.Node.ID != "node_1" {
		t.Errorf("Expected Node.ID 'node_1', got '%s'", result.Node.ID)
	}
	if result.Chunk.ID != "chunk_1" {
		t.Errorf("Expected Chunk.ID 'chunk_1', got '%s'", result.Chunk.ID)
	}
	if result.Score != 0.95 {
		t.Errorf("Expected Score 0.95, got %f", result.Score)
	}
	if result.Context != "Relevant context" {
		t.Errorf("Expected Context 'Relevant context', got '%s'", result.Context)
	}
}

func TestQueryRequest_WithFilters(t *testing.T) {
	request := QueryRequest{
		Query:     "Test query",
		TopK:      10,
		Filters: map[string]string{
			"documentType": "pdf",
			"language":     "en",
		},
		MaxMemory:   100 * 1024 * 1024, // 100MB
		StreamResults: true,
	}

	if request.Query != "Test query" {
		t.Errorf("Expected Query 'Test query', got '%s'", request.Query)
	}
	if request.TopK != 10 {
		t.Errorf("Expected TopK 10, got %d", request.TopK)
	}
	if len(request.Filters) != 2 {
		t.Errorf("Expected 2 filters, got %d", len(request.Filters))
	}
	if request.Filters["documentType"] != "pdf" {
		t.Errorf("Expected Filters['documentType'] 'pdf', got '%s'", request.Filters["documentType"])
	}
	if request.Filters["language"] != "en" {
		t.Errorf("Expected Filters['language'] 'en', got '%s'", request.Filters["language"])
	}
	if request.MaxMemory != 100*1024*1024 {
		t.Errorf("Expected MaxMemory 104857600, got %d", request.MaxMemory)
	}
	if !request.StreamResults {
		t.Error("Expected StreamResults to be true")
	}
}

func TestQueryRequest_NoFilters(t *testing.T) {
	request := QueryRequest{
		Query:       "Simple query",
		TopK:        5,
		MaxMemory:   50 * 1024 * 1024, // 50MB
		StreamResults: false,
	}

	if request.Query != "Simple query" {
		t.Errorf("Expected Query 'Simple query', got '%s'", request.Query)
	}
	if request.TopK != 5 {
		t.Errorf("Expected TopK 5, got %d", request.TopK)
	}
	if request.Filters != nil {
		t.Errorf("Expected nil filters, got %v", request.Filters)
	}
	if request.MaxMemory != 50*1024*1024 {
		t.Errorf("Expected MaxMemory 52428800, got %d", request.MaxMemory)
	}
	if request.StreamResults {
		t.Error("Expected StreamResults to be false")
	}
}

func TestQueryResponse_Basic(t *testing.T) {
	response := QueryResponse{
		Results: []SearchResult{
			{
				Node: Node{
					ID:   "node_1",
					Type: "document",
				},
				Chunk: DocumentChunk{
					ID:          "chunk_1",
					DocumentID:  "doc_1",
					Content:     "Test result",
					ChunkNumber: 1,
					TotalChunks: 5,
				},
				Score:   0.95,
				Context: "Test context",
			},
		},
		Total:       1,
		MemoryUsed:  1024 * 1024, // 1MB
		IsComplete:  true,
		NextCursor:  "cursor_123",
	}

	if len(response.Results) != 1 {
		t.Errorf("Expected 1 result, got %d", len(response.Results))
	}
	if response.Total != 1 {
		t.Errorf("Expected Total 1, got %d", response.Total)
	}
	if response.MemoryUsed != 1024*1024 {
		t.Errorf("Expected MemoryUsed 1048576, got %d", response.MemoryUsed)
	}
	if !response.IsComplete {
		t.Error("Expected IsComplete to be true")
	}
	if response.NextCursor != "cursor_123" {
		t.Errorf("Expected NextCursor 'cursor_123', got '%s'", response.NextCursor)
	}
}

func TestQueryResponse_LargeResultSet(t *testing.T) {
	results := make([]SearchResult, 100)
	for i := range results {
		results[i] = SearchResult{
			Node: Node{
				ID:   fmt.Sprintf("node_%d", i),
				Type: "document",
			},
			Chunk: DocumentChunk{
				ID:          fmt.Sprintf("chunk_%d", i),
				DocumentID:  "doc_1",
				Content:     fmt.Sprintf("Content %d", i),
				ChunkNumber: i + 1,
				TotalChunks: 100,
			},
			Score:   float64(i) / 100.0,
			Context: fmt.Sprintf("Context %d", i),
		}
	}

	response := QueryResponse{
		Results:     results,
		Total:       100,
		MemoryUsed:  10 * 1024 * 1024, // 10MB
		IsComplete:  false, // Partial results due to memory limits
		NextCursor:  "cursor_100",
	}

	if len(response.Results) != 100 {
		t.Errorf("Expected 100 results, got %d", len(response.Results))
	}
	if response.Total != 100 {
		t.Errorf("Expected Total 100, got %d", response.Total)
	}
	if response.MemoryUsed != 10*1024*1024 {
		t.Errorf("Expected MemoryUsed 10485760, got %d", response.MemoryUsed)
	}
	if response.IsComplete {
		t.Error("Expected IsComplete to be false for partial results")
	}
	if response.NextCursor != "cursor_100" {
		t.Errorf("Expected NextCursor 'cursor_100', got '%s'", response.NextCursor)
	}
}
