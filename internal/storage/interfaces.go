package storage

import (
	"context"
	"graph-rag-ex/internal/models"
)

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
	SaveChunk(ctx context.Context, chunk *models.Chunk) error
	GetChunk(ctx context.Context, id string) (*models.Chunk, error)
	GetChunksByDocument(ctx context.Context, documentID string) ([]*models.Chunk, error)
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
