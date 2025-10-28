# Graph RAG Application Development Guide

## Project Overview
- Go-based Graph Retrieval Augmented Generation application
- File-based standalone database systems for graph and embedding storage
- OpenAI-compatible LLM services (Ollama, Claude, etc.) for embeddings and chat
- Data extraction from PDF, MS Word, MS Excel, and image files
- Light open-source solutions for data extraction without external dependencies

## Commands
```bash
# Build project
go build ./...

# Test all packages
go test ./...

# Run single test
go test -run TestName ./...

# Run tests with coverage
go test -cover ./...

# Format code
go fmt ./...

# Lint code (install golangci-lint if not available)
golangci-lint run

# Install dependencies
go mod tidy

# Download dependencies
go mod download

# Vendor dependencies
go mod vendor
```

## Code Style Guidelines
- **Imports**: Standard library first, then third-party, then local packages
- **Formatting**: Use go fmt for consistent formatting
- **Types**: Prefer typed structs over maps for data models
- **Naming**: camelCase for variables/functions, PascalCase for exported names
- **Error handling**: Always check and handle errors explicitly
- **Context**: Pass context as first parameter for functions that need it
- **Documentation**: All public functions and types should have comments
- **Logging**: Use structured logging (suggested: zerolog or logrus)
- **Testing**: Write tests for all business logic, use table-driven tests when possible

## Project Structure Recommendations
- `cmd/` - Main application entry points
- `internal/` - Internal application packages
- `pkg/` - Reusable public packages
- `config/` - Configuration files and loading logic
- `storage/` - Database and file storage implementations
- `extractors/` - Data extraction modules for different file types
- `embeddings/` - Embedding generation and management
- `graph/` - Graph data structure and algorithms
- `llm/` - LLM service integration
- `api/` - HTTP API handlers and middleware
- `utils/` - Utility functions and helpers

## Database & Storage
- Use file-based embedded databases (suggested: BadgerDB, Pebble, or similar)
- Implement repository pattern for data access
- Support both graph and vector/embedding storage
- Ensure ACID properties for graph operations
- Implement proper indexing for fast retrieval

## Data Extraction
- PDF extraction using pure Go libraries (no external dependencies)
- Office document support for Word and Excel files
- Image text extraction capabilities
- Modular extractor interface for easy extension
- Error handling for unsupported or corrupted files

## LLM Integration
- OpenAI-compatible API interface
- Support for multiple LLM providers
- Embedding generation endpoints
- Chat completion endpoints
- Proper rate limiting and retry logic
- Configuration-driven LLM selection