# API Endpoints Usage Guide

This guide provides comprehensive documentation for all API endpoints in the Graph RAG application, including memory optimization features.

## 🚀 Base Configuration

### Server Configuration
```yaml
# config.yaml
server:
  host: "localhost"
  port: 8080
  max_memory_usage: 2147483648  # 2GB
  debug: true
```

### Memory Manager Initialization
```go
// Initialize memory manager (typically in main.go)
memoryManager := utils.NewMemoryManager(cfg.Server.MaxMemoryUsage)
defer memoryManager.Close()

// Memory monitoring middleware
r.Use(func(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        start := time.Now()
        next.ServeHTTP(w, r)

        // Log memory usage for slow requests
        if time.Since(start) > 10*time.Second {
            metrics := memoryManager.GetMetrics()
            log.Printf("Slow request: %s %s took %v, memory: %d/%d bytes",
                r.Method, r.URL.Path, time.Since(start), metrics.CurrentUsage, metrics.PeakUsage)
        }
    })
})
```

## 📋 Core API Endpoints

### 1. Document Upload with Memory Optimization

**Endpoint**: `POST /upload`

**Description**: Upload and process documents with memory-aware processing for large files

**Request**:
```
POST /upload
Content-Type: multipart/form-data

Form fields:
- file: Document file (PDF, DOCX, XLSX, or image)
- metadata: Optional JSON string with document metadata
```

**Curl Example**:
```bash
# Small file upload
curl -X POST -F "file=@document.pdf" http://localhost:8080/upload

# Large file with memory monitoring
curl -X POST -F "file=@large_document.pdf" \
     -H "Content-Type: multipart/form-data" \
     http://localhost:8080/upload
```

**Response**:
```json
{
  "documentId": "doc_abc123",
  "chunks": 15,
  "processingTime": "2.5s",
  "memoryUsed": 1048576,
  "totalMemory": 1073741824
}
```

**Memory Optimization Features**:
- **Automatic streaming detection**: Files > 10MB are processed with streaming
- **Memory limit validation**: Returns 503 if server memory is too high
- **Progress tracking**: Memory usage included in response
- **Chunk size optimization**: Adaptive chunking based on available memory

**Error Responses**:
```json
// Memory limit exceeded
{
  "error": "Server memory usage is high, please try again later",
  "code": 503
}

// File too large
{
  "error": "File too large: 157286400 bytes (max: 52428800)",
  "code": 400
}

// Processing failed
{
  "error": "Failed to extract document: memory limit exceeded",
  "code": 500
}
```

### 2. Query Knowledge Base with Memory Constraints

**Endpoint**: `POST /query`

**Description**: Query the knowledge base with memory-aware result processing

**Request**:
```
POST /query
Content-Type: application/json

{
  "query": "Your question here",
  "topK": 10,
  "filters": {
    "documentType": "pdf"
  },
  "maxMemory": 104857600,
  "streamResults": true
}
```

**Curl Example**:
```bash
# Basic query
curl -X POST -H "Content-Type: application/json" \
     -d '{"query": "What is the main topic?", "topK": 5}' \
     http://localhost:8080/query

# Memory-constrained query
curl -X POST -H "Content-Type: application/json" \
     -d '{
       "query": "Analyze the financial data",
       "topK": 20,
       "maxMemory": 52428800,
       "streamResults": true
     }' \
     http://localhost:8080/query
```

**Response**:
```json
{
  "results": [
    {
      "documentId": "doc_abc123",
      "chunkId": "chunk_xyz789",
      "content": "Relevant content here...",
      "score": 0.95,
      "metadata": {
        "pageNumber": 15
      }
    }
  ],
  "totalResults": 1,
  "memoryUsed": 2097152,
  "isComplete": true,
  "processingTime": "150ms"
}
```

**Memory Optimization Features**:
- **Dynamic result limiting**: Automatically reduces topK if memory is constrained
- **Memory tracking**: Real-time memory usage during query processing
- **Streaming support**: Optional streaming for large result sets
- **Memory validation**: Pre-query memory availability check

**Error Responses**:
```json
// Insufficient memory
{
  "error": "Insufficient memory for query processing",
  "code": 400
}

// Query failed
{
  "error": "Query failed: embedding generation error",
  "code": 500
}
```

### 3. Real-time Memory Metrics

**Endpoint**: `GET /metrics/memory`

**Description**: Get real-time memory usage metrics and garbage collection statistics

**Request**:
```
GET /metrics/memory
```

**Curl Example**:
```bash
# Get current memory metrics
curl http://localhost:8080/metrics/memory
```

**Response**:
```json
{
  "totalAllocated": 104857600,
  "currentUsage": 52428800,
  "peakUsage": 78643200,
  "gcCount": 15,
  "lastGCTime": "2024-01-01T12:00:00Z",
  "availableMemory": 1048576000,
  "memoryLimit": 1073741824,
  "usagePercent": 7.3
}
```

**Usage Examples**:

1. **Monitor memory in real-time**:
```bash
watch -n 5 'curl -s http://localhost:8080/metrics/memory | jq'
```

2. **Check if server can handle large requests**:
```bash
curl http://localhost:8080/metrics/memory | jq '.usagePercent'
```

3. **Integration with monitoring systems**:
```bash
# Prometheus-style metrics endpoint
curl http://localhost:8080/metrics/memory | jq -r '
  "memory_current_bytes \(.currentUsage)
   memory_peak_bytes \(.peakUsage)
   memory_limit_bytes \(.memoryLimit)
   memory_usage_percent \(.usagePercent)
   gc_count \(.gcCount)"
'
```

### 4. Document Retrieval

**Endpoint**: `GET /documents/{documentId}`

**Description**: Retrieve a specific document with its chunks and metadata

**Request**:
```
GET /documents/{documentId}
```

**Curl Example**:
```bash
# Get document details
curl http://localhost:8080/documents/doc_abc123
```

**Response**:
```json
{
  "id": "doc_abc123",
  "title": "Document Title",
  "type": "pdf",
  "size": 10485760,
  "contentType": "application/pdf",
  "metadata": {
    "author": "John Doe",
    "createdDate": "2024-01-01",
    "pageCount": 50
  },
  "chunks": [
    {
      "id": "chunk_1",
      "content": "First chunk content...",
      "chunkNumber": 1,
      "totalChunks": 15,
      "byteOffset": 0,
      "byteLength": 65536,
      "embedding": [0.1, 0.2, 0.3, ...]
    }
  ],
  "memoryUsed": 1048576,
  "createdAt": "2024-01-01T12:00:00Z",
  "updatedAt": "2024-01-01T12:05:00Z"
}
```

**Memory Optimization Features**:
- **Lazy loading**: Content loaded on-demand for large documents
- **Chunk metadata**: Memory-efficient chunk information
- **Size tracking**: Document and chunk size information

### 5. Health Check with Memory Status

**Endpoint**: `GET /status`

**Description**: Get application health status with memory information

**Request**:
```
GET /status
```

**Curl Example**:
```bash
# Get application status
curl http://localhost:8080/status
```

**Response**:
```json
{
  "status": "healthy",
  "version": "1.1.0",
  "uptime": "2h34m12s",
  "memory": {
    "current": 52428800,
    "peak": 78643200,
    "total": 1073741824,
    "available": 1021313024
  },
  "documents": {
    "total": 1500,
    "chunks": 15000
  },
  "timestamp": "2024-01-01T12:00:00Z"
}
```

## 🎯 Memory Optimization Endpoints

### 6. Memory Configuration Update

**Endpoint**: `POST /admin/memory/config`

**Description**: Update memory configuration dynamically (admin only)

**Request**:
```
POST /admin/memory/config
Content-Type: application/json
Authorization: Bearer <admin-token>

{
  "maxMemoryUsage": 2147483648,
  "gcThreshold": 0.8,
  "monitoringInterval": 30
}
```

**Curl Example**:
```bash
curl -X POST -H "Content-Type: application/json" \
     -H "Authorization: Bearer admin-token" \
     -d '{
       "maxMemoryUsage": 2147483648,
       "gcThreshold": 0.8,
       "monitoringInterval": 30
     }' \
     http://localhost:8080/admin/memory/config
```

**Response**:
```json
{
  "message": "Memory configuration updated",
  "newConfig": {
    "maxMemoryUsage": 2147483648,
    "gcThreshold": 0.8,
    "monitoringInterval": 30
  }
}
```

### 7. Force Garbage Collection

**Endpoint**: `POST /admin/memory/gc`

**Description**: Force garbage collection (admin only)

**Request**:
```
POST /admin/memory/gc
Authorization: Bearer <admin-token>
```

**Curl Example**:
```bash
curl -X POST -H "Authorization: Bearer admin-token" \
     http://localhost:8080/admin/memory/gc
```

**Response**:
```json
{
  "message": "Garbage collection completed",
  "memoryFreed": 26214400,
  "newMemoryUsage": 26214400,
  "timestamp": "2024-01-01T12:00:00Z"
}
```

### 8. Memory Usage History

**Endpoint**: `GET /admin/memory/history`

**Description**: Get memory usage history (admin only)

**Request**:
```
GET /admin/memory/history?hours=24
Authorization: Bearer <admin-token>
```

**Curl Example**:
```bash
curl -H "Authorization: Bearer admin-token" \
     "http://localhost:8080/admin/memory/history?hours=24"
```

**Response**:
```json
{
  "history": [
    {
      "timestamp": "2024-01-01T11:00:00Z",
      "memoryUsage": 52428800,
      "peakUsage": 78643200,
      "gcTriggered": false
    },
    {
      "timestamp": "2024-01-01T11:30:00Z",
      "memoryUsage": 73400320,
      "peakUsage": 78643200,
      "gcTriggered": true
    }
  ],
  "summary": {
    "avgMemoryUsage": 62914560,
    "maxMemoryUsage": 78643200,
    "gcCount": 5,
    "totalMemoryFreed": 131072000
  }
}
```

## 📊 Advanced Query Endpoints

### 9. Batch Query Processing

**Endpoint**: `POST /query/batch`

**Description**: Process multiple queries efficiently with memory optimization

**Request**:
```
POST /query/batch
Content-Type: application/json

{
  "queries": [
    {
      "query": "First question",
      "topK": 5
    },
    {
      "query": "Second question",
      "topK": 10
    }
  ],
  "maxMemory": 104857600,
  "parallel": true
}
```

**Curl Example**:
```bash
curl -X POST -H "Content-Type: application/json" \
     -d '{
       "queries": [
         {"query": "Financial analysis", "topK": 5},
         {"query": "Technical specifications", "topK": 10}
       ],
       "maxMemory": 52428800,
       "parallel": true
     }' \
     http://localhost:8080/query/batch
```

**Response**:
```json
{
  "results": [
    {
      "query": "Financial analysis",
      "results": [...],
      "processingTime": "100ms"
    },
    {
      "query": "Technical specifications",
      "results": [...],
      "processingTime": "150ms"
    }
  ],
  "totalProcessingTime": "150ms",
  "memoryUsed": 3145728,
  "batchSize": 2
}
```

### 10. Streaming Query Results

**Endpoint**: `POST /query/stream`

**Description**: Get query results as a stream for large result sets

**Request**:
```
POST /query/stream
Content-Type: application/json

{
  "query": "Your question here",
  "topK": 100,
  "maxMemory": 52428800
}
```

**Curl Example**:
```bash
# Stream results
curl -X POST -H "Content-Type: application/json" \
     -d '{"query": "Large dataset analysis", "topK": 1000, "maxMemory": 52428800}' \
     http://localhost:8080/query/stream
```

**Response Stream**:
```json
{"type":"chunk","data":{"chunkNumber":1,"totalChunks":10,"results":[...]}}

{"type":"chunk","data":{"chunkNumber":2,"totalChunks":10,"results":[...]}}

{"type":"complete","data":{"totalResults":100,"processingTime":"2.5s","memoryUsed":52428800}}
```

## 🔧 Configuration Examples

### 11. Complete API Usage Example

```bash
#!/bin/bash

# Set base URL
BASE_URL="http://localhost:8080"

# Check memory status before upload
echo "Checking memory status..."
MEMORY_STATUS=$(curl -s "$BASE_URL/metrics/memory" | jq '.usagePercent')
echo "Current memory usage: ${MEMORY_STATUS}%"

# Upload a large document
echo "Uploading large document..."
curl -X POST -F "file=@large_document.pdf" \
     "$BASE_URL/upload" | jq .

# Query the knowledge base
echo "Querying knowledge base..."
curl -X POST -H "Content-Type: application/json" \
     -d '{
       "query": "What are the key findings in this document?",
       "topK": 10,
       "maxMemory": 52428800
     }' \
     "$BASE_URL/query" | jq .

# Get final memory status
echo "Final memory status:"
curl -s "$BASE_URL/metrics/memory" | jq .
```

### 12. Memory-Aware Batch Processing

```bash
#!/bin/bash

# Process multiple documents with memory awareness
BASE_URL="http://localhost:8080"
MAX_MEMORY=52428800  # 50MB

for file in documents/*.pdf; do
    # Check available memory
    AVAILABLE=$(curl -s "$BASE_URL/metrics/memory" | jq '.availableMemory')
    if [ "$AVAILABLE" -lt "$MAX_MEMORY" ]; then
        echo "Waiting for memory to free up..."
        sleep 10
        continue
    fi

    echo "Processing $file..."
    curl -X POST -F "file=@$file" "$BASE_URL/upload" | jq .
done
```

## 📈 Monitoring Integration

### Prometheus Metrics

```bash
# Scrape memory metrics for Prometheus
curl -s http://localhost:8080/metrics/memory | jq -r '
  "graph_rag_memory_current_bytes " + (.currentUsage|tostring) + "\n" +
  "graph_rag_memory_peak_bytes " + (.peakUsage|tostring) + "\n" +
  "graph_rag_memory_limit_bytes " + (.memoryLimit|tostring) + "\n" +
  "graph_rag_memory_usage_percent " + (.usagePercent|tostring) + "\n" +
  "graph_rag_gc_count " + (.gcCount|tostring)
'
```

### Health Check Integration

```bash
# Kubernetes liveness probe
curl -f http://localhost:8080/status || exit 1

# Kubernetes readiness probe with memory check
MEMORY_USAGE=$(curl -s http://localhost:8080/metrics/memory | jq '.usagePercent')
if (( $(echo "$MEMORY_USAGE > 90" | bc -l) )); then
    exit 1
fi
```

## ⚠️ Error Handling

### Common Error Responses

```json
// 400 Bad Request
{
  "error": "Invalid request parameters",
  "details": "maxMemory must be positive",
  "code": 400
}

// 401 Unauthorized
{
  "error": "Authentication required",
  "code": 401
}

// 403 Forbidden
{
  "error": "Insufficient permissions",
  "code": 403
}

// 429 Too Many Requests
{
  "error": "Rate limit exceeded",
  "retryAfter": 60,
  "code": 429
}

// 503 Service Unavailable
{
  "error": "Server memory usage is high, please try again later",
  "memoryUsage": 85.5,
  "code": 503
}
```

## 🎯 Performance Tips

### 1. Memory-Efficient Queries
- Use `maxMemory` parameter to prevent memory exhaustion
- Enable `streamResults` for large result sets
- Consider `topK` reduction for memory-constrained environments

### 2. Large File Uploads
- Files > 10MB automatically use streaming processing
- Monitor memory usage during upload with `/metrics/memory`
- Use chunked uploads for very large files (>100MB)

### 3. Batch Operations
- Use batch endpoints for multiple operations
- Enable parallel processing when memory allows
- Monitor memory usage during batch operations

### 4. Monitoring
- Regularly check `/metrics/memory` for memory trends
- Set up alerts for high memory usage (>80%)
- Use `/status` for overall system health

This comprehensive guide covers all API endpoints with memory optimization features, providing everything needed to effectively use the Graph RAG application in production environments.