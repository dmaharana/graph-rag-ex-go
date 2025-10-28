package models

import (
	"testing"
	"time"
)

func TestDocumentCreation(t *testing.T) {
	doc := &Document{
		ID:        "test-id",
		Title:     "Test Document",
		Content:   "This is test content",
		Type:      "pdf",
		FilePath:  "/path/to/file.pdf",
		Metadata:  map[string]string{"author": "test"},
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if doc.ID != "test-id" {
		t.Errorf("Expected ID to be 'test-id', got '%s'", doc.ID)
	}

	if doc.Title != "Test Document" {
		t.Errorf("Expected Title to be 'Test Document', got '%s'", doc.Title)
	}

	if doc.Type != "pdf" {
		t.Errorf("Expected Type to be 'pdf', got '%s'", doc.Type)
	}
}

func TestChunkCreation(t *testing.T) {
	chunk := &Chunk{
		ID:         "chunk-1",
		DocumentID: "doc-1",
		Content:    "This is a test chunk",
		Metadata:   map[string]string{"page": "1"},
		Embedding:  []float32{0.1, 0.2, 0.3},
		CreatedAt:  time.Now(),
	}

	if chunk.ID != "chunk-1" {
		t.Errorf("Expected ID to be 'chunk-1', got '%s'", chunk.ID)
	}

	if chunk.DocumentID != "doc-1" {
		t.Errorf("Expected DocumentID to be 'doc-1', got '%s'", chunk.DocumentID)
	}

	if len(chunk.Embedding) != 3 {
		t.Errorf("Expected embedding length to be 3, got %d", len(chunk.Embedding))
	}
}
