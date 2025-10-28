package utils

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"runtime"
	"sync"
	"time"
)

// StreamReader provides memory-efficient reading of large files
type StreamReader struct {
	reader   *bufio.Reader
	buffer   []byte
	chunkSize int
	mu       sync.Mutex
}

// NewStreamReader creates a new stream reader
func NewStreamReader(reader io.Reader, chunkSize int) *StreamReader {
	return &StreamReader{
		reader:   bufio.NewReader(reader),
		buffer:   make([]byte, chunkSize),
		chunkSize: chunkSize,
	}
}

// ReadChunks reads file in chunks and processes them
func (sr *StreamReader) ReadChunks(processor func([]byte) error) error {
	sr.mu.Lock()
	defer sr.mu.Unlock()

	for {
		n, err := sr.reader.Read(sr.buffer)
		if n > 0 {
			chunk := make([]byte, n)
			copy(chunk, sr.buffer[:n])

			if err := processor(chunk); err != nil {
				return err
			}
		}

		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("error reading chunk: %w", err)
		}
	}

	return nil
}

// ReadLines reads file line by line with memory efficiency
func (sr *StreamReader) ReadLines(processor func(string) error) error {
	scanner := bufio.NewScanner(sr.reader)
	scanner.Buffer(make([]byte, 0, sr.chunkSize), sr.chunkSize)

	lineCount := 0
	for scanner.Scan() {
		if err := processor(scanner.Text()); err != nil {
			return err
		}

		lineCount++
		// Periodic garbage collection for very large files
		if lineCount%10000 == 0 {
			runtime.GC()
		}
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("error scanning file: %w", err)
	}

	return nil
}

// StreamWriter provides memory-efficient writing of large files
type StreamWriter struct {
	writer   *bufio.Writer
	chunkSize int
	mu       sync.Mutex
}

// NewStreamWriter creates a new stream writer
func NewStreamWriter(writer io.Writer, chunkSize int) *StreamWriter {
	return &StreamWriter{
		writer:   bufio.NewWriter(writer),
		chunkSize: chunkSize,
	}
}

// WriteChunks writes data in chunks
func (sw *StreamWriter) WriteChunks(chunks <-chan []byte) error {
	sw.mu.Lock()
	defer sw.mu.Unlock()

	for chunk := range chunks {
		if _, err := sw.writer.Write(chunk); err != nil {
			return fmt.Errorf("error writing chunk: %w", err)
		}

		// Periodic flush to prevent buffer overflow
		if len(chunk) >= sw.chunkSize {
			if err := sw.writer.Flush(); err != nil {
				return fmt.Errorf("error flushing buffer: %w", err)
			}
		}
	}

	return sw.writer.Flush()
}

// FileStreamProcessor processes files with configurable memory usage
type FileStreamProcessor struct {
	chunkSize   int
	memoryLimit int64
	processor   func([]byte) error
}

// NewFileStreamProcessor creates a new file stream processor
func NewFileStreamProcessor(chunkSize int, memoryLimit int64, processor func([]byte) error) *FileStreamProcessor {
	return &FileStreamProcessor{
		chunkSize:   chunkSize,
		memoryLimit: memoryLimit,
		processor:   processor,
	}
}

// ProcessFile processes a file in streaming fashion
func (fsp *FileStreamProcessor) ProcessFile(filePath string) error {
	file, err := os.Open(filePath)
	if err != nil {
		return fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	// Get file info for memory management
	fileInfo, err := file.Stat()
	if err != nil {
		return fmt.Errorf("failed to get file info: %w", err)
	}

	// Check if file fits in memory
	if fileInfo.Size() <= fsp.memoryLimit {
		// Small file: read entirely
		content, err := io.ReadAll(file)
		if err != nil {
			return fmt.Errorf("failed to read file: %w", err)
		}
		return fsp.processor(content)
	}

	// Large file: process in chunks
	reader := NewStreamReader(file, fsp.chunkSize)
	return reader.ReadChunks(fsp.processor)
}

// ConcurrentStreamProcessor processes streams concurrently with memory limits
type ConcurrentStreamProcessor struct {
	numWorkers   int
	chunkSize    int
	memoryLimit  int64
	processor    func([]byte) error
	memoryUsed   int64
	mu           sync.Mutex
}

// NewConcurrentStreamProcessor creates a new concurrent stream processor
func NewConcurrentStreamProcessor(numWorkers, chunkSize int, memoryLimit int64, processor func([]byte) error) *ConcurrentStreamProcessor {
	return &ConcurrentStreamProcessor{
		numWorkers:  numWorkers,
		chunkSize:   chunkSize,
		memoryLimit: memoryLimit,
		processor:   processor,
	}
}

// Process processes data with multiple workers
func (csp *ConcurrentStreamProcessor) Process(data []byte) error {
	if len(data) <= csp.chunkSize {
		return csp.processor(data)
	}

	// Create worker pool
	jobs := make(chan []byte, csp.numWorkers)
	var wg sync.WaitGroup

	// Start workers
	for i := 0; i < csp.numWorkers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			csp.worker(jobs)
		}()
	}

	// Split data into chunks and send to workers
	for i := 0; i < len(data); i += csp.chunkSize {
		end := i + csp.chunkSize
		if end > len(data) {
			end = len(data)
		}

		chunk := make([]byte, end-i)
		copy(chunk, data[i:end])

		// Check memory limits before sending
		csp.mu.Lock()
		if csp.memoryUsed+int64(len(chunk)) > csp.memoryLimit {
			csp.mu.Unlock()
			// Wait for memory to free up
			time.Sleep(10 * time.Millisecond)
			i -= csp.chunkSize // Retry this chunk
			continue
		}
		csp.memoryUsed += int64(len(chunk))
		csp.mu.Unlock()

		jobs <- chunk
	}

	close(jobs)
	wg.Wait()

	return nil
}

func (csp *ConcurrentStreamProcessor) worker(jobs <-chan []byte) {
	for chunk := range jobs {
		csp.processor(chunk)

		// Release memory
		csp.mu.Lock()
		csp.memoryUsed -= int64(len(chunk))
		csp.mu.Unlock()
	}
}

// ContextualStreamReader reads files with context preservation
type ContextualStreamReader struct {
	reader     *bufio.Reader
	chunkSize  int
	contextSize int
	overlap    []byte
}

// NewContextualStreamReader creates a new contextual stream reader
func NewContextualStreamReader(reader io.Reader, chunkSize, contextSize int) *ContextualStreamReader {
	return &ContextualStreamReader{
		reader:     bufio.NewReader(reader),
		chunkSize:  chunkSize,
		contextSize: contextSize,
	}
}

// ReadChunksWithContext reads chunks with overlapping context
func (csr *ContextualStreamReader) ReadChunksWithContext(processor func([]byte, []byte) error) error {
	var previousContext []byte

	for {
		// Read chunk
		chunk := make([]byte, csr.chunkSize)
		n, err := io.ReadFull(csr.reader, chunk)
		if err == io.EOF {
			// Process remaining data
			if n > 0 {
				chunk = chunk[:n]
				return processor(previousContext, chunk)
			}
			break
		}
		if err != nil && err != io.ErrUnexpectedEOF {
			return fmt.Errorf("error reading chunk: %w", err)
		}

		chunk = chunk[:n]

		// Process chunk with previous context
		if err := processor(previousContext, chunk); err != nil {
			return err
		}

		// Update context for next iteration
		if len(chunk) > csr.contextSize {
			previousContext = chunk[len(chunk)-csr.contextSize:]
		} else {
			previousContext = chunk
		}
	}

	return nil
}

// BufferedFileWriter provides buffered writing with memory management
type BufferedFileWriter struct {
	file      *os.File
	buffer    []byte
	bufferPos int
	chunkSize int
	mu        sync.Mutex
}

// NewBufferedFileWriter creates a new buffered file writer
func NewBufferedFileWriter(filePath string, bufferSize int) (*BufferedFileWriter, error) {
	file, err := os.Create(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to create file: %w", err)
	}

	return &BufferedFileWriter{
		file:      file,
		buffer:    make([]byte, bufferSize),
		bufferPos: 0,
		chunkSize: bufferSize,
	}, nil
}

// Write writes data to the buffer
func (bfw *BufferedFileWriter) Write(data []byte) error {
	bfw.mu.Lock()
	defer bfw.mu.Unlock()

	for len(data) > 0 {
		// Check if buffer has space
		space := len(bfw.buffer) - bfw.bufferPos
		if space == 0 {
			// Buffer is full, flush it
			if _, err := bfw.file.Write(bfw.buffer); err != nil {
				return fmt.Errorf("failed to flush buffer: %w", err)
			}
			bfw.bufferPos = 0
			space = len(bfw.buffer)
		}

		// Write as much as possible to buffer
		copySize := Min(len(data), space)
		copy(bfw.buffer[bfw.bufferPos:], data[:copySize])
		bfw.bufferPos += copySize
		data = data[copySize:]
	}

	return nil
}

// Flush flushes the buffer to file
func (bfw *BufferedFileWriter) Flush() error {
	bfw.mu.Lock()
	defer bfw.mu.Unlock()

	if bfw.bufferPos > 0 {
		_, err := bfw.file.Write(bfw.buffer[:bfw.bufferPos])
		if err != nil {
			return fmt.Errorf("failed to flush buffer: %w", err)
		}
		bfw.bufferPos = 0
	}

	return nil
}

// Close closes the writer and flushes any remaining data
func (bfw *BufferedFileWriter) Close() error {
	if err := bfw.Flush(); err != nil {
		return err
	}
	return bfw.file.Close()
}