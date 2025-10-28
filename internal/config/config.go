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
	Host  string `json:"host"`
	Port  int    `json:"port"`
	Debug bool   `json:"debug"`
}

// StorageConfig contains storage settings
type StorageConfig struct {
	Type     string `json:"type"` // badger, pebble, etc.
	Path     string `json:"path"`
	InMemory bool   `json:"inMemory"`
}

// LLMConfig contains LLM service settings
type LLMConfig struct {
	Provider string `json:"provider"` // openai, ollama, claude
	Endpoint string `json:"endpoint"`
	APIKey   string `json:"apiKey"`
	Model    string `json:"model"`
}

// ExtractorsConfig contains extractor settings
type ExtractorsConfig struct {
	MaxFileSizeMB int `json:"maxFileSizeMB"`
	MaxWorkers    int `json:"maxWorkers"`
}

// DefaultConfig returns a default configuration
func DefaultConfig() *Config {
	return &Config{
		Server: ServerConfig{
			Host:  "localhost",
			Port:  8080,
			Debug: true,
		},
		Storage: StorageConfig{
			Type:     "badger",
			Path:     "./data",
			InMemory: false,
		},
		LLM: LLMConfig{
			Provider: "ollama",
			Endpoint: "http://localhost:11434",
			Model:    "llama3",
		},
		Extractors: ExtractorsConfig{
			MaxFileSizeMB: 50,
			MaxWorkers:    4,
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
