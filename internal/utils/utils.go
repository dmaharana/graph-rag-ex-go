package utils

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
)

// GenerateID creates a unique ID based on content
func GenerateID(content string) string {
	hash := sha256.Sum256([]byte(content))
	return hex.EncodeToString(hash[:])
}

// GenerateTimestampID creates a timestamp-based ID
func GenerateTimestampID() string {
	return time.Now().Format("20060102150405") + "-" + GenerateRandomString(8)
}

// GetFileExtension returns the file extension without the dot
func GetFileExtension(filename string) string {
	ext := strings.ToLower(filepath.Ext(filename))
	if len(ext) > 0 && ext[0] == '.' {
		return ext[1:]
	}
	return ext
}

// GenerateRandomString generates a random string of given length
func GenerateRandomString(length int) string {
	// In a real implementation, use crypto/rand
	// For now, this is a placeholder
	return GenerateID(string(rune(length)))
}

// ChunkText splits text into chunks of approximately maxTokens length
func ChunkText(text string, maxTokens int) []string {
	words := strings.Fields(text)
	var chunks []string
	var currentChunk []string
	currentLength := 0

	for _, word := range words {
		wordLength := len(word) + 1 // +1 for space
		if currentLength+wordLength > maxTokens && len(currentChunk) > 0 {
			chunks = append(chunks, strings.Join(currentChunk, " "))
			currentChunk = []string{word}
			currentLength = wordLength
		} else {
			currentChunk = append(currentChunk, word)
			currentLength += wordLength
		}
	}

	if len(currentChunk) > 0 {
		chunks = append(chunks, strings.Join(currentChunk, " "))
	}

	return chunks
}

// ChunkTextStreaming processes text in memory-efficient way for large content
func ChunkTextStreaming(textReader io.Reader, maxTokens int, maxMemory int64) ([]string, error) {
	scanner := bufio.NewScanner(textReader)
	scanner.Split(bufio.ScanWords)

	var chunks []string
	var currentChunk []string
	currentLength := 0
	currentChunkSize := 0

	// Estimate memory usage
	const avgWordSize = 10 // Average word size in bytes
	const chunkOverhead = 1024 // Overhead for chunk storage

	for scanner.Scan() {
		word := scanner.Text()
		wordLength := len(word) + 1 // +1 for space

		// Check memory limits
		if int64(currentChunkSize+len(word)+len(chunks)*chunkOverhead) > maxMemory {
			// Force chunk completion to stay within memory limits
			if len(currentChunk) > 0 {
				chunks = append(chunks, strings.Join(currentChunk, " "))
				currentChunk = currentChunk[:0]
				currentLength = 0
				currentChunkSize = 0
			}
		}

		if currentLength+wordLength > maxTokens && len(currentChunk) > 0 {
			chunks = append(chunks, strings.Join(currentChunk, " "))
			currentChunk = []string{word}
			currentLength = wordLength
			currentChunkSize += len(word)
		} else {
			currentChunk = append(currentChunk, word)
			currentLength += wordLength
			currentChunkSize += len(word)
		}
	}

	if len(currentChunk) > 0 {
		chunks = append(chunks, strings.Join(currentChunk, " "))
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("error scanning text: %w", err)
	}

	return chunks, nil
}

// ChunkFile processes large files and returns chunks without loading entire file into memory
func ChunkFile(filePath string, maxTokens int, maxMemory int64) ([]string, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	return ChunkTextStreaming(file, maxTokens, maxMemory)
}

// ReadAll reads all bytes from an io.Reader with memory limits
func ReadAll(reader io.Reader) ([]byte, error) {
	return io.ReadAll(reader)
}

// ReadAllStreaming reads large files in chunks to avoid memory issues
func ReadAllStreaming(reader io.Reader, maxMemory int64) ([]byte, error) {
	var buf bytes.Buffer
	var totalRead int64
	chunkSize := int64(32 * 1024) // 32KB chunks

	// Use bufio.Reader for efficient reading
	bufferedReader := bufio.NewReader(reader)

	for {
		// Check memory limits
		if totalRead >= maxMemory {
			return nil, fmt.Errorf("file exceeds maximum allowed size: %d bytes", maxMemory)
		}

		// Read in chunks
		chunk := make([]byte, Min(int(chunkSize), int(maxMemory-totalRead)))
		n, err := bufferedReader.Read(chunk)

		if n > 0 {
			buf.Write(chunk[:n])
			totalRead += int64(n)
		}

		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("error reading file: %w", err)
		}
	}

	return buf.Bytes(), nil
}

// ProcessLargeTextFile processes large text files line by line
func ProcessLargeTextFile(filePath string, processor func(string) error, maxMemory int64) error {
	file, err := os.Open(filePath)
	if err != nil {
		return fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	// Get file size for memory management
	stat, err := file.Stat()
	if err != nil {
		return fmt.Errorf("failed to get file stats: %w", err)
	}

	// If file is smaller than maxMemory, use simple approach
	if stat.Size() <= maxMemory {
		content, err := io.ReadAll(file)
		if err != nil {
			return fmt.Errorf("failed to read file: %w", err)
		}
		return processor(string(content))
	}

	// For large files, process line by line
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 0, 64*1024), 64*1024) // 64KB buffer

	lineCount := 0
	var currentChunk strings.Builder
	chunkSize := 0
	const maxChunkSize = 1024 * 1024 // 1MB chunks

	for scanner.Scan() {
		line := scanner.Text()
		lineSize := len(line) + 1 // +1 for newline

		// Check if adding this line would exceed chunk size
		if chunkSize+lineSize > maxChunkSize && chunkSize > 0 {
			// Process current chunk
			if err := processor(currentChunk.String()); err != nil {
				return err
			}
			currentChunk.Reset()
			chunkSize = 0
		}

		currentChunk.WriteString(line)
		currentChunk.WriteByte('\n')
		chunkSize += lineSize
		lineCount++

		// Memory safety check
		if lineCount%10000 == 0 {
			runtime.GC() // Force garbage collection periodically
		}
	}

	// Process remaining chunk
	if chunkSize > 0 {
		if err := processor(currentChunk.String()); err != nil {
			return err
		}
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("error scanning file: %w", err)
	}

	return nil
}

// GetAvailableMemory returns available system memory in bytes
func GetAvailableMemory() int64 {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	// Use 80% of available memory as safe limit
	// This is a rough estimate - in production, use proper system calls
	totalMemory := int64(8 * 1024 * 1024 * 1024) // 8GB fallback
	if m.Sys > 0 {
		totalMemory = int64(m.Sys)
	}

	return int64(float64(totalMemory) * 0.8)
}

// BufferedWriter provides memory-efficient writing with configurable buffer size
type BufferedWriter struct {
	writer  *bufio.Writer
	buffer  []byte
	maxSize int
	mu      sync.Mutex
}

// NewBufferedWriter creates a new buffered writer with specified buffer size
func NewBufferedWriter(writer io.Writer, bufferSize int) *BufferedWriter {
	return &BufferedWriter{
		writer:  bufio.NewWriterSize(writer, bufferSize),
		buffer:  make([]byte, 0, bufferSize),
		maxSize: bufferSize,
	}
}

// Write writes data to the buffer
func (bw *BufferedWriter) Write(data []byte) (int, error) {
	bw.mu.Lock()
	defer bw.mu.Unlock()

	if len(data) > bw.maxSize {
		// If data is larger than buffer, flush first then write directly
		if len(bw.buffer) > 0 {
			if _, err := bw.writer.Write(bw.buffer); err != nil {
				return 0, err
			}
			bw.buffer = bw.buffer[:0]
		}
		return bw.writer.Write(data)
	}

	// Add to buffer if it fits
	if len(bw.buffer)+len(data) <= bw.maxSize {
		bw.buffer = append(bw.buffer, data...)
		return len(data), nil
	}

	// Buffer is full, flush and then add new data
	if err := bw.Flush(); err != nil {
		return 0, err
	}

	bw.buffer = append(bw.buffer[:0], data...)
	return len(data), nil
}

// Flush writes buffer contents to underlying writer
func (bw *BufferedWriter) Flush() error {
	bw.mu.Lock()
	defer bw.mu.Unlock()

	if len(bw.buffer) > 0 {
		_, err := bw.writer.Write(bw.buffer)
		if err != nil {
			return err
		}
		bw.buffer = bw.buffer[:0]
	}

	return bw.writer.Flush()
}

// Close closes the writer and flushes any remaining data
func (bw *BufferedWriter) Close() error {
	if err := bw.Flush(); err != nil {
		return err
	}
	if closer, ok := bw.writer.Writer.(io.Closer); ok {
		return closer.Close()
	}
	return nil
}

// Min returns the minimum of two integers
func Min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// Max returns the maximum of two integers
func Max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
