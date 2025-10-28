package config

import (
	"encoding/json"
	"io"
	"os"
)

// Config represents the application configuration
type Config struct {
	Server     ServerConfig     `json:"server"`
	Storage    StorageConfig    `json:"storage"`
	LLM        LLMConfig        `json:"llm"`
	Extractors ExtractorsConfig `json:"extractors"`
}

// ServerConfig contains server settings
type ServerConfig struct {
	Host             string `json:"host"`
	Port             int    `json:"port"`
	Debug            bool   `json:"debug"`
	MetricsInterval  int    `json:"metricsInterval"` // Metrics collection interval in seconds
	MaxMemoryUsage   int64  `json:"maxMemoryUsage"`  // Maximum memory usage in bytes
}

// StorageConfig contains storage settings
type StorageConfig struct {
	Type        string `json:"type"`        // badger, pebble, etc.
	Path        string `json:"path"`
	InMemory    bool   `json:"inMemory"`
	MaxMemory   int64  `json:"maxMemory"`   // Maximum memory usage in bytes
	EnableStreaming bool `json:"enableStreaming"` // Enable streaming for large files
}

// LLMConfig contains LLM service settings
type LLMConfig struct {
	Provider    string `json:"provider"` // openai, ollama, claude
	Endpoint    string `json:"endpoint"`
	APIKey      string `json:"apiKey"`
	Model       string `json:"model"`
	MaxMemory   int64  `json:"maxMemory"`   // Maximum memory usage in bytes
	MaxBatchSize int   `json:"maxBatchSize"` // Maximum batch size for embeddings
	Timeout     int    `json:"timeout"`     // Request timeout in seconds
}

// ExtractorsConfig contains extractor settings
type ExtractorsConfig struct {
	MaxFileSizeMB   int   `json:"maxFileSizeMB"`
	MaxWorkers      int   `json:"maxWorkers"`
	MaxMemory       int64 `json:"maxMemory"`        // Maximum memory usage in bytes
	StreamProcessing bool `json:"streamProcessing"` // Enable streaming for large files
	ChunkSize       int   `json:"chunkSize"`        // Base chunk size in bytes
}

// DefaultConfig returns a default configuration
func DefaultConfig() *Config {
	return &Config{
		Server: ServerConfig{
			Host:            "localhost",
			Port:            8080,
			Debug:           true,
			MetricsInterval: 30, // 30 seconds
			MaxMemoryUsage:  2147483648, // 2GB
		},
		Storage: StorageConfig{
			Type:          "badger",
			Path:          "./data",
			InMemory:      false,
			MaxMemory:     1073741824, // 1GB
			EnableStreaming: true,
		},
		LLM: LLMConfig{
			Provider:    "ollama",
			Endpoint:    "http://localhost:11434",
			Model:       "llama3",
			MaxMemory:   536870912, // 512MB
			MaxBatchSize: 100,
			Timeout:     30, // 30 seconds
		},
		Extractors: ExtractorsConfig{
			MaxFileSizeMB:  50,
			MaxWorkers:     4,
			MaxMemory:      1073741824, // 1GB
			StreamProcessing: true,
			ChunkSize:      1048576, // 1MB
		},
	}
}

// LoadConfig loads configuration from a JSON file
func LoadConfig(path string) (*Config, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	return ParseConfig(file)
}

// ParseConfig parses configuration from an io.Reader
func ParseConfig(reader io.Reader) (*Config, error) {
	decoder := json.NewDecoder(reader)
	var config Config
	if err := decoder.Decode(&config); err != nil {
		return nil, err
	}
	return &config, nil
}
