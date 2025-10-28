# Graph RAG Application

A Go-based Graph Retrieval Augmented Generation application with file-based storage and advanced memory optimization.

## Features

- Document processing for PDF, Word, Excel, and image files
- Graph-based knowledge representation
- Vector embeddings with semantic search
- OpenAI-compatible LLM integration
- File-based standalone database system
- **Memory-optimized processing** for large files
- **Streaming document extraction**
- **Adaptive chunking** based on available memory
- **Real-time memory monitoring** and management

## Quick Start

1. Install dependencies:
```bash
go mod download
```

2. Run the application:
```bash
go run cmd/main.go
```

## Memory Optimization Features

### Memory Manager
- Configurable memory limits for large file processing
- Real-time memory usage tracking
- Automatic garbage collection triggers
- Memory allocation/deallocation tracking

### Streaming Processing
- Process files without loading entire content into memory
- Support for large files (100MB+)
- Configurable buffer sizes for optimal performance

### Adaptive Chunking
- Dynamic chunk size adjustment based on available memory
- File size-based chunk optimization
- Memory-efficient processing for very large documents

### Batched Operations
- Batch embedding generation to avoid memory overflow
- Streaming response processing
- Configurable batch sizes

## Configuration

Create a `config.json` file or use environment variables:

```json
{
  "server": {
    "host": "localhost",
    "port": 8080,
    "debug": true,
    "maxMemoryUsage": 2147483648
  },
  "storage": {
    "type": "badger",
    "path": "./data",
    "inMemory": false,
    "maxMemory": 1073741824
  },
  "llm": {
    "provider": "ollama",
    "endpoint": "http://localhost:11434",
    "model": "llama3",
    "maxBatchSize": 100,
    "maxMemory": 536870912
  },
  "extractors": {
    "maxFileSizeMB": 50,
    "maxWorkers": 4,
    "streamProcessing": true,
    "maxMemory": 1073741824
  }
}
```

## API Endpoints

### Memory Metrics
```
GET /metrics/memory
```
Returns current memory usage, peak usage, and garbage collection statistics.

### Document Upload with Memory Management
```
POST /upload
```
Supports streaming uploads with memory limits and progress tracking.

### Query with Memory Constraints
```
POST /query
```
Includes memory usage information in responses and supports streaming results.

## Project Structure

```
├── cmd/                  # Main application entry points
├── internal/
│   ├── config/          # Configuration management
│   ├── storage/         # Database storage implementations
│   ├── models/          # Data models and structures
│   ├── extractors/      # Document extraction modules
│   ├── embeddings/      # Embedding generation and management
│   ├── graph/           # Graph data structure and algorithms
│   ├── llm/             # LLM service integration
│   ├── api/             # HTTP API handlers
│   └── utils/           # Utility functions
│       ├── memory.go    # Memory management utilities
│       ├── streaming.go # Streaming processing utilities
│       └── utils.go     # General utilities
├── examples/
│   └── memory_optimization_example.go  # Memory optimization examples
└── go.mod
```

## Memory Optimization Examples

See `examples/memory_optimization_example.go` for complete examples of:

- Streaming large text file processing
- Adaptive chunking based on available memory
- Batched embedding generation with streaming responses
- Real-time stream processing with memory limits
- Memory monitoring and garbage collection

## Development

- Run tests: `go test ./...`
- Format code: `go fmt ./...`
- Build binary: `go build ./...`
- Run memory optimization tests: `go test ./internal/utils/... -v`

## Memory Monitoring

The application provides real-time memory monitoring:

```bash
# Get current memory metrics
curl http://localhost:8080/metrics/memory

# Response:
{
  "totalAllocated": 104857600,
  "currentUsage": 52428800,
  "peakUsage": 78643200,
  "gcCount": 15,
  "lastGCTime": "2024-01-01T12:00:00Z"
}
```

## Performance Tuning

### For Large Files (100MB+)
- Enable streaming processing
- Use adaptive chunking
- Set appropriate memory limits
- Monitor memory usage during processing

### For High-Throughput Scenarios
- Configure batch sizes for embedding generation
- Use concurrent processing with memory limits
- Implement result caching
- Monitor and tune garbage collection

## Contributing

When contributing memory optimization features:

1. Add tests for new memory management functionality
2. Update the memory optimization examples
3. Document memory usage patterns
4. Test with large files to ensure stability