package models

import "time"

// Document represents a source document with memory optimization
type Document struct {
	ID          string            `json:"id"`
	Title       string            `json:"title"`
	Content     string            `json:"content"`
	Type        string            `json:"type"` // pdf, docx, xlsx, image
	FilePath    string            `json:"filePath"`
	Metadata    map[string]string `json:"metadata"`
	Size        int64             `json:"size"` // File size in bytes
	ContentType string            `json:"content_type"`
	CreatedAt   time.Time         `json:"createdAt"`
	UpdatedAt   time.Time         `json:"updatedAt"`
	// Memory optimization: lazy load content for large documents
	ContentLoaded bool `json:"-"` // Internal flag to track if content is loaded
}

// DocumentChunk represents a memory-efficient chunk of a document
type DocumentChunk struct {
	ID           string            `json:"id"`
	DocumentID   string            `json:"documentId"`
	Content      string            `json:"content"`
	Metadata     map[string]string `json:"metadata"`
	Embedding    []float32         `json:"embedding"`
	ChunkNumber  int               `json:"chunkNumber"`
	TotalChunks  int               `json:"totalChunks"`
	ByteOffset   int64             `json:"byteOffset"`
	ByteLength   int               `json:"byteLength"`
	CreatedAt    time.Time         `json:"createdAt"`
}

// Node represents a node in the graph with memory tracking
type Node struct {
	ID         string            `json:"id"`
	Type       string            `json:"type"` // document, chunk, entity, concept
	Properties map[string]string `json:"properties"`
	Size       int64             `json:"size"` // Memory usage in bytes
	CreatedAt  time.Time         `json:"createdAt"`
	UpdatedAt  time.Time         `json:"updatedAt"`
}

// Edge represents a relationship between nodes
type Edge struct {
	ID         string            `json:"id"`
	SourceID   string            `json:"sourceId"`
	TargetID   string            `json:"targetId"`
	Type       string            `json:"type"` // contains, references, similar, related
	Weight     float64           `json:"weight"`
	Properties map[string]string `json:"properties"`
	CreatedAt  time.Time         `json:"createdAt"`
}

// SearchResult represents a search result with memory info
type SearchResult struct {
	Node    Node    `json:"node"`
	Chunk   DocumentChunk `json:"chunk"`
	Score   float64 `json:"score"`
	Context string  `json:"context"`
}

// QueryRequest represents a search query with memory constraints
type QueryRequest struct {
	Query       string            `json:"query"`
	TopK        int               `json:"topK"`
	Filters     map[string]string `json:"filters"`
	MaxMemory   int64             `json:"maxMemory"` // Maximum memory to use for search
	StreamResults bool            `json:"streamResults"` // Enable streaming for large result sets
}

// QueryResponse represents search results with memory info
type QueryResponse struct {
	Results     []SearchResult `json:"results"`
	Total       int            `json:"total"`
	MemoryUsed  int64          `json:"memoryUsed"`
	IsComplete  bool           `json:"isComplete"` // False if results were truncated due to memory limits
	NextCursor  string         `json:"nextCursor,omitempty"` // For pagination
}

// DocumentProcessingConfig contains configuration for processing large documents
type DocumentProcessingConfig struct {
	MaxFileSize       int64 `json:"maxFileSize"`       // Maximum file size in bytes
	ChunkSize         int   `json:"chunkSize"`         // Number of tokens per chunk
	OverlapSize       int   `json:"overlapSize"`       // Number of overlapping tokens
	MaxMemoryUsage    int64 `json:"maxMemoryUsage"`    // Maximum memory usage in bytes
	StreamProcessing  bool  `json:"streamProcessing"`  // Enable streaming for large files
	BatchSize         int   `json:"batchSize"`         // Batch size for embedding generation
	EnableCompression bool  `json:"enableCompression"` // Enable content compression
}

// ProcessingMetrics tracks memory and performance metrics
type ProcessingMetrics struct {
	TotalDocuments   int64             `json:"totalDocuments"`
	TotalChunks      int64             `json:"totalChunks"`
	TotalMemoryUsed  int64             `json:"totalMemoryUsed"`
	AverageChunkSize int64             `json:"averageChunkSize"`
	ProcessingTime   time.Duration     `json:"processingTime"`
	MemoryEfficiency float64           `json:"memoryEfficiency"`
	LastError        string            `json:"lastError,omitempty"`
	ErrorMessage     string            `json:"errorMessage,omitempty"`
}
