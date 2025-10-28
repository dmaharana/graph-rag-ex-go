package main

import (
    "context"
    "fmt"
    "log"
    "os"
    "graph-rag-ex/internal/config"
    "graph-rag-ex/internal/models"
    "graph-rag-ex/internal/storage"
    "graph-rag-ex/internal/utils"
)

func main() {
    // Load configuration
    cfg := config.DefaultConfig()

    // Create temporary storage
    tempDir, err := os.MkdirTemp("", "graph-rag-demo-*")
    if err != nil {
        log.Fatalf("Failed to create temp dir: %v", err)
    }
    defer os.RemoveAll(tempDir)

    cfg.Storage.Path = tempDir

    // Initialize storage
    repoFactory, err := storage.NewBadgerRepositoryFactory(cfg.Storage.Path)
    if err != nil {
        log.Fatalf("Failed to initialize storage: %v", err)
    }
    defer repoFactory.Close()

    repo := repoFactory.Documents()
    ctx := context.Background()

    fmt.Println("=== Graph RAG Foundation Demo ===")

    // Create a test document
    doc := &models.Document{
        ID:       utils.GenerateTimestampID(),
        Title:    "Sample Document",
        Content:  "This is a sample document for testing the Graph RAG foundation. It contains some text that we can use to verify our storage and retrieval systems work correctly.",
        Type:     "txt",
        FilePath: "/tmp/sample.txt",
        Metadata: map[string]string{
            "author":    "Demo User",
            "source":    "generated",
            "createdAt": "2025-10-28",
        },
    }

    fmt.Printf("Creating document: %s\n", doc.Title)

    // Save the document
    err = repo.SaveDocument(ctx, doc)
    if err != nil {
        log.Fatalf("Failed to save document: %v", err)
    }
    fmt.Println("✓ Document saved successfully")

    // Retrieve the document
    retrievedDoc, err := repo.GetDocument(ctx, doc.ID)
    if err != nil {
        log.Fatalf("Failed to retrieve document: %v", err)
    }
    fmt.Printf("✓ Retrieved document: %s\n", retrievedDoc.Title)

    // List documents
    docs, err := repo.ListDocuments(ctx, 10, 0)
    if err != nil {
        log.Fatalf("Failed to list documents: %v", err)
    }
    fmt.Printf("✓ Found %d document(s) in storage\n", len(docs))

    // Search for documents
    searchResults, err := repo.SearchDocuments(ctx, "sample")
    if err != nil {
        log.Fatalf("Failed to search documents: %v", err)
    }
    fmt.Printf("✓ Search found %d document(s)\n", len(searchResults))

    // Test utility functions
    fmt.Println("\n=== Utility Functions Demo ===")
    testID := utils.GenerateID("test content")
    fmt.Printf("Generated ID: %s\n", testID)

    ext := utils.GetFileExtension("document.pdf")
    fmt.Printf("File extension: %s\n", ext)

    chunks := utils.ChunkText("This is a test sentence. This is another test sentence.", 5)
    fmt.Printf("Text chunks: %d\n", len(chunks))

    fmt.Println("\n=== Demo Complete ===")
    fmt.Printf("All components working correctly!\n")
    fmt.Printf("Storage location: %s\n", tempDir)
}