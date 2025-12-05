package config

import (
	"os"
	"testing"
)

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()

	if cfg.OutputDir != "./download" {
		t.Errorf("Expected default OutputDir './download', got '%s'", cfg.OutputDir)
	}

	if cfg.Workers != 15 {
		t.Errorf("Expected default Workers 15, got %d", cfg.Workers)
	}

	if cfg.Concurrency != 5 {
		t.Errorf("Expected default Concurrency 5, got %d", cfg.Concurrency)
	}

	if cfg.BlockSize != 4*1024*1024 {
		t.Errorf("Expected default BlockSize 4MB, got %d", cfg.BlockSize)
	}

	if cfg.RetryAttempts != 3 {
		t.Errorf("Expected default RetryAttempts 3, got %d", cfg.RetryAttempts)
	}
}

func TestValidate_MissingConnectionString(t *testing.T) {
	cfg := DefaultConfig()
	cfg.ConnectionString = ""
	cfg.ContainerName = "test-container"

	err := cfg.Validate()
	if err == nil {
		t.Error("Expected error for missing connection string")
	}
}

func TestValidate_MissingContainerName(t *testing.T) {
	cfg := DefaultConfig()
	cfg.ConnectionString = "DefaultEndpointsProtocol=https;AccountName=test;AccountKey=dGVzdGtleQ=="
	cfg.ContainerName = ""

	err := cfg.Validate()
	if err == nil {
		t.Error("Expected error for missing container name")
	}
}

func TestValidate_InvalidConnectionString(t *testing.T) {
	cfg := DefaultConfig()
	cfg.ConnectionString = "invalid-connection-string"
	cfg.ContainerName = "test-container"

	err := cfg.Validate()
	if err == nil {
		t.Error("Expected error for invalid connection string format")
	}
}

func TestValidate_WorkersOutOfRange(t *testing.T) {
	tests := []struct {
		name    string
		workers int
		wantErr bool
	}{
		{"Zero workers", 0, true},
		{"Negative workers", -1, true},
		{"Too many workers", 101, true},
		{"Valid workers lower bound", 1, false},
		{"Valid workers upper bound", 100, false},
		{"Valid workers middle", 15, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := DefaultConfig()
			cfg.ConnectionString = "DefaultEndpointsProtocol=https;AccountName=test;AccountKey=dGVzdGtleQ=="
			cfg.ContainerName = "test-container"
			cfg.Workers = tt.workers

			err := cfg.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidate_ConcurrencyOutOfRange(t *testing.T) {
	tests := []struct {
		name        string
		concurrency int
		wantErr     bool
	}{
		{"Zero concurrency", 0, true},
		{"Negative concurrency", -1, true},
		{"Too high concurrency", 21, true},
		{"Valid concurrency lower", 1, false},
		{"Valid concurrency upper", 20, false},
		{"Valid concurrency middle", 5, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := DefaultConfig()
			cfg.ConnectionString = "DefaultEndpointsProtocol=https;AccountName=test;AccountKey=dGVzdGtleQ=="
			cfg.ContainerName = "test-container"
			cfg.Concurrency = tt.concurrency

			err := cfg.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidate_BlockSizeOutOfRange(t *testing.T) {
	tests := []struct {
		name      string
		blockSize int64
		wantErr   bool
	}{
		{"Too small block size", 512*1024, true},
		{"Too large block size", 101*1024*1024, true},
		{"Valid block size lower", 1 * 1024 * 1024, false},
		{"Valid block size upper", 100 * 1024 * 1024, false},
		{"Valid block size middle", 4 * 1024 * 1024, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := DefaultConfig()
			cfg.ConnectionString = "DefaultEndpointsProtocol=https;AccountName=test;AccountKey=dGVzdGtleQ=="
			cfg.ContainerName = "test-container"
			cfg.BlockSize = tt.blockSize

			err := cfg.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidate_RetryAttemptsOutOfRange(t *testing.T) {
	tests := []struct {
		name          string
		retryAttempts int
		wantErr       bool
	}{
		{"Negative retries", -1, true},
		{"Too many retries", 11, true},
		{"Valid retries zero", 0, false},
		{"Valid retries upper", 10, false},
		{"Valid retries middle", 3, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := DefaultConfig()
			cfg.ConnectionString = "DefaultEndpointsProtocol=https;AccountName=test;AccountKey=dGVzdGtleQ=="
			cfg.ContainerName = "test-container"
			cfg.RetryAttempts = tt.retryAttempts

			err := cfg.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidate_OutputDirectoryCreation(t *testing.T) {
	// Use temp directory for test
	tempDir := os.TempDir() + "/azure-downloader-test"
	defer os.RemoveAll(tempDir)

	cfg := DefaultConfig()
	cfg.ConnectionString = "DefaultEndpointsProtocol=https;AccountName=test;AccountKey=dGVzdGtleQ=="
	cfg.ContainerName = "test-container"
	cfg.OutputDir = tempDir

	err := cfg.Validate()
	if err != nil {
		t.Errorf("Validate() should create output directory, got error: %v", err)
	}

	// Verify directory was created
	if _, err := os.Stat(tempDir); os.IsNotExist(err) {
		t.Error("Output directory was not created")
	}
}

func TestValidate_DryRunSkipsDirectoryCreation(t *testing.T) {
	cfg := DefaultConfig()
	cfg.ConnectionString = "DefaultEndpointsProtocol=https;AccountName=test;AccountKey=dGVzdGtleQ=="
	cfg.ContainerName = "test-container"
	cfg.OutputDir = "/invalid/path/that/should/not/be/created"
	cfg.DryRun = true

	err := cfg.Validate()
	if err != nil {
		t.Errorf("Validate() in dry-run mode should not fail on directory creation, got: %v", err)
	}
}

func TestValidate_ValidConfiguration(t *testing.T) {
	cfg := DefaultConfig()
	cfg.ConnectionString = "DefaultEndpointsProtocol=https;AccountName=testaccount;AccountKey=dGVzdGtleQ=="
	cfg.ContainerName = "test-container"

	err := cfg.Validate()
	if err != nil {
		t.Errorf("Validate() should pass for valid configuration, got error: %v", err)
	}
}
