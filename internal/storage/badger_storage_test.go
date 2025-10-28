package storage

import (
	"context"
	"graph-rag-ex/internal/models"
	"os"
	"testing"
)

func TestBadgerDocumentRepository(t *testing.T) {
	// Create a temporary directory for testing
	tempDir, err := os.MkdirTemp("", "badger-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Create repository factory
	factory, err := NewBadgerRepositoryFactory(tempDir)
	if err != nil {
		t.Fatalf("Failed to create repository factory: %v", err)
	}
	defer factory.Close()

	repo := factory.Documents()

	ctx := context.Background()

	// Test document creation
	testDoc := &models.Document{
		ID:       "test-1",
		Title:    "Test Document",
		Content:  "This is test content",
		Type:     "pdf",
		FilePath: "/test/file.pdf",
		Metadata: map[string]string{"author": "test"},
	}

	// Test SaveDocument
	err = repo.SaveDocument(ctx, testDoc)
	if err != nil {
		t.Fatalf("Failed to save document: %v", err)
	}

	// Test GetDocument
	retrievedDoc, err := repo.GetDocument(ctx, "test-1")
	if err != nil {
		t.Fatalf("Failed to get document: %v", err)
	}

	if retrievedDoc.Title != "Test Document" {
		t.Errorf("Expected title 'Test Document', got '%s'", retrievedDoc.Title)
	}

	if retrievedDoc.Content != "This is test content" {
		t.Errorf("Expected content 'This is test content', got '%s'", retrievedDoc.Content)
	}

	// Test ListDocuments
	docs, err := repo.ListDocuments(ctx, 10, 0)
	if err != nil {
		t.Fatalf("Failed to list documents: %v", err)
	}

	if len(docs) != 1 {
		t.Errorf("Expected 1 document, got %d", len(docs))
	}

	// Test SearchDocuments
	searchResults, err := repo.SearchDocuments(ctx, "Test")
	if err != nil {
		t.Fatalf("Failed to search documents: %v", err)
	}

	if len(searchResults) != 1 {
		t.Errorf("Expected 1 search result, got %d", len(searchResults))
	}
}
