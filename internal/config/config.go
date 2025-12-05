package config

import (
	"errors"
	"fmt"
	"os"
	"strings"
)

// Config holds the application configuration
type Config struct {
	ConnectionString string
	ContainerName    string
	OutputDir        string
	Workers          int
	Concurrency      int   // Per-file chunk concurrency
	BlockSize        int64 // Download block size in bytes
	RetryAttempts    int
	DryRun           bool
	Overwrite        bool
	Prefix           string // Optional blob name prefix filter
	Verbose          bool
}

// DefaultConfig returns configuration with sensible defaults
func DefaultConfig() *Config {
	return &Config{
		OutputDir:     "./download",
		Workers:       15,                   // Optimized for 20MB files
		Concurrency:   5,                    // 5 parallel chunks per file
		BlockSize:     4 * 1024 * 1024,      // 4MB blocks
		RetryAttempts: 3,
		DryRun:        false,
		Overwrite:     false,
		Prefix:        "",
		Verbose:       false,
	}
}

// Validate checks if the configuration is valid
func (c *Config) Validate() error {
	if c.ConnectionString == "" {
		return errors.New("connection string is required")
	}

	if c.ContainerName == "" {
		return errors.New("container name is required")
	}

	// Basic validation of connection string format
	if !strings.Contains(c.ConnectionString, "AccountName") ||
	   !strings.Contains(c.ConnectionString, "AccountKey") {
		return errors.New("invalid connection string format - must contain AccountName and AccountKey")
	}

	if c.Workers < 1 || c.Workers > 100 {
		return errors.New("workers must be between 1 and 100")
	}

	if c.Concurrency < 1 || c.Concurrency > 20 {
		return errors.New("concurrency must be between 1 and 20")
	}

	if c.BlockSize < 1*1024*1024 || c.BlockSize > 100*1024*1024 {
		return errors.New("block size must be between 1MB and 100MB")
	}

	if c.RetryAttempts < 0 || c.RetryAttempts > 10 {
		return errors.New("retry attempts must be between 0 and 10")
	}

	// Ensure output directory exists or can be created
	if !c.DryRun {
		if err := os.MkdirAll(c.OutputDir, 0755); err != nil {
			return fmt.Errorf("failed to create output directory: %w", err)
		}
	}

	return nil
}
