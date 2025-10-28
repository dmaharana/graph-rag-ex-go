package llm

import (
	"context"
)

// EmbeddingRequest represents a request for embedding generation
type EmbeddingRequest struct {
	Texts []string `json:"texts"`
	Model string   `json:"model"`
	// BatchSize allows processing large text arrays in batches to avoid memory issues
	BatchSize int `json:"batch_size,omitempty"`
}

// EmbeddingResponse represents the response from embedding service
type EmbeddingResponse struct {
	Embeddings [][]float32 `json:"embeddings"`
	Model      string      `json:"model"`
	// BatchInfo provides information about batched processing
	BatchInfo *BatchInfo `json:"batch_info,omitempty"`
}

// BatchInfo contains information about batched processing
type BatchInfo struct {
	TotalBatches int `json:"total_batches"`
	CurrentBatch int `json:"current_batch"`
	TotalItems   int `json:"total_items"`
	ProcessedItems int `json:"processed_items"`
}

// ChatRequest represents a chat completion request
type ChatRequest struct {
	Messages    []Message `json:"messages"`
	Model       string    `json:"model"`
	MaxTokens   int       `json:"max_tokens,omitempty"`
	Temperature float64   `json:"temperature,omitempty"`
}

// Message represents a chat message
type Message struct {
	Role    string `json:"role"` // system, user, assistant
	Content string `json:"content"`
}

// ChatResponse represents a chat completion response
type ChatResponse struct {
	Message Message `json:"message"`
	Model   string  `json:"model"`
	Usage   Usage   `json:"usage"`
}

// Usage represents token usage information
type Usage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

// LLMService provides access to language model services
type LLMService interface {
	// GenerateEmbeddings generates embeddings for the given texts
	// For large text arrays, consider using GenerateEmbeddingsBatch
	GenerateEmbeddings(ctx context.Context, req *EmbeddingRequest) (*EmbeddingResponse, error)

	// GenerateEmbeddingsBatch generates embeddings for large text arrays in batches
	// Returns a channel for streaming results to avoid memory issues
	GenerateEmbeddingsBatch(ctx context.Context, req *EmbeddingRequest) (<-chan *BatchResponse, error)

	// Chat creates a chat completion
	Chat(ctx context.Context, req *ChatRequest) (*ChatResponse, error)

	// GetModel returns the configured model name
	GetModel() string

	// SetMaxBatchSize configures the maximum batch size for embedding generation
	SetMaxBatchSize(size int)

	// GetMaxBatchSize returns the current maximum batch size
	GetMaxBatchSize() int
}

// BatchResponse represents a batch response for streaming embedding generation
type BatchResponse struct {
	Embeddings [][]float32 `json:"embeddings"`
	Error      error       `json:"-"`
	BatchInfo  *BatchInfo  `json:"batch_info,omitempty"`
}
