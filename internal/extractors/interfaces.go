package extractors

import (
	"context"
	"graph-rag-ex/internal/models"
	"io"
)

// DocumentExtractor extracts text and metadata from files
type DocumentExtractor interface {
	// SupportedExtensions returns the file extensions this extractor supports
	SupportedExtensions() []string

	// Extract extracts text and metadata from a file
	// For large files, consider using ExtractStreaming
	Extract(ctx context.Context, reader io.Reader, filename string) (*models.Document, error)

	// ExtractStreaming extracts text from large files using streaming
	// Returns a channel for streaming chunks to avoid loading entire file into memory
	ExtractStreaming(ctx context.Context, reader io.Reader, filename string, chunkSize int) (<-chan *ExtractChunk, error)

	// CanHandle checks if this extractor can handle the given file extension
	CanHandle(extension string) bool

	// SetMaxFileSize sets the maximum file size for extraction (in bytes)
	SetMaxFileSize(size int64)

	// GetMaxFileSize returns the current maximum file size limit
	GetMaxFileSize() int64
}

// ExtractChunk represents a chunk of extracted text
type ExtractChunk struct {
	Text       string    `json:"text"`
	Metadata   ChunkMeta `json:"metadata"`
	Error      error     `json:"-"`
	IsComplete bool      `json:"is_complete"`
}

// ChunkMeta contains metadata about an extraction chunk
type ChunkMeta struct {
	ChunkNumber int     `json:"chunk_number"`
	TotalChunks int     `json:"total_chunks"`
	FileOffset  int64   `json:"file_offset"`
	ByteLength  int     `json:"byte_length"`
	Timestamp   int64   `json:"timestamp"`
}

// ExtractorRegistry manages document extractors
type ExtractorRegistry interface {
	// Register adds an extractor to the registry
	Register(extractor DocumentExtractor)

	// Extract extracts text using the appropriate extractor
	// For large files, consider using ExtractStreaming
	Extract(ctx context.Context, reader io.Reader, filename string) (*models.Document, error)

	// ExtractStreaming extracts text from large files using streaming
	// Returns a channel for streaming chunks to avoid memory issues
	ExtractStreaming(ctx context.Context, reader io.Reader, filename string, chunkSize int) (<-chan *ExtractChunk, error)

	// GetExtractor returns the extractor for the given extension
	GetExtractor(extension string) (DocumentExtractor, bool)

	// SetMemoryLimit sets the maximum memory usage for extraction (in bytes)
	SetMemoryLimit(limit int64)

	// GetMemoryLimit returns the current memory limit
	GetMemoryLimit() int64
}
