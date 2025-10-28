package storage

import (
	"context"
	"graph-rag-ex/internal/models"
)

// Storage provides access to the storage layer
type Storage interface {
	// Document operations
	SaveDocument(doc *models.Document) error
	GetDocument(id string) (*models.Document, error)
	DeleteDocument(id string) error
	ListDocuments(filter map[string]string) ([]*models.Document, error)

	// Chunk operations
	SaveChunk(chunk *models.DocumentChunk) error
	GetChunk(id string) (*models.DocumentChunk, error)
	DeleteChunk(id string) error
	GetChunksByDocument(documentID string) ([]*models.DocumentChunk, error)

	// Graph operations
	SaveNode(node *models.Node) error
	GetNode(id string) (*models.Node, error)
	DeleteNode(id string) error
	GetNodesByType(nodeType string) ([]*models.Node, error)

	SaveEdge(edge *models.Edge) error
	GetEdge(id string) (*models.Edge, error)
	DeleteEdge(id string) error
	GetEdgesBySource(sourceID string) ([]*models.Edge, error)
	GetEdgesByTarget(targetID string) ([]*models.Edge, error)

	// Search operations
	Search(ctx context.Context, query []float32, topK int, filters map[string]string) ([]*models.SearchResult, error)

	// Vector operations
	SaveVector(id string, vector []float32) error
	GetVector(id string) ([]float32, error)
	DeleteVector(id string) error

	// Index operations
	CreateIndex(ctx context.Context, name string, vectorSize int) error
	DropIndex(ctx context.Context, name string) error

	// Transaction operations
	BeginTransaction(ctx context.Context) (Transaction, error)

	// Utility operations
	Close() error
}

// Transaction represents a database transaction
type Transaction interface {
	SaveDocument(doc *models.Document) error
	SaveChunk(chunk *models.DocumentChunk) error
	SaveNode(node *models.Node) error
	SaveEdge(edge *models.Edge) error
	SaveVector(id string, vector []float32) error
	Commit() error
	Rollback() error
}

// DocumentRepository handles document storage operations
type DocumentRepository interface {
	SaveDocument(ctx context.Context, doc *models.Document) error
	GetDocument(ctx context.Context, id string) (*models.Document, error)
	ListDocuments(ctx context.Context, limit, offset int) ([]*models.Document, error)
	DeleteDocument(ctx context.Context, id string) error
	SearchDocuments(ctx context.Context, query string) ([]*models.Document, error)
}

// ChunkRepository handles chunk storage operations
type ChunkRepository interface {
	SaveChunk(ctx context.Context, chunk *models.DocumentChunk) error
	GetChunk(ctx context.Context, id string) (*models.DocumentChunk, error)
	GetChunksByDocument(ctx context.Context, documentID string) ([]*models.DocumentChunk, error)
	DeleteChunksByDocument(ctx context.Context, documentID string) error
}

// GraphRepository handles graph operations
type GraphRepository interface {
	SaveNode(ctx context.Context, node *models.Node) error
	GetNode(ctx context.Context, id string) (*models.Node, error)
	DeleteNode(ctx context.Context, id string) error
	SaveEdge(ctx context.Context, edge *models.Edge) error
	GetEdges(ctx context.Context, sourceID, edgeType string) ([]*models.Edge, error)
	GetNodeEdges(ctx context.Context, nodeID string) ([]*models.Edge, error)
	DeleteEdge(ctx context.Context, id string) error
	FindSimilarNodes(ctx context.Context, embedding []float32, limit int) ([]models.Node, []float32, error)
}

// RepositoryFactory creates repository instances
type RepositoryFactory interface {
	Documents() DocumentRepository
	Chunks() ChunkRepository
	Graph() GraphRepository
}
