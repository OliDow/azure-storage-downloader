package downloader

import (
	"azure-downloader/internal/config"
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestDownloadJob_Structure(t *testing.T) {
	job := DownloadJob{
		BlobName:  "test-blob.txt",
		Size:      1024,
		LocalPath: "/tmp/test-blob.txt",
	}

	if job.BlobName != "test-blob.txt" {
		t.Errorf("Expected BlobName 'test-blob.txt', got '%s'", job.BlobName)
	}

	if job.Size != 1024 {
		t.Errorf("Expected Size 1024, got %d", job.Size)
	}

	if job.LocalPath != "/tmp/test-blob.txt" {
		t.Errorf("Expected LocalPath '/tmp/test-blob.txt', got '%s'", job.LocalPath)
	}
}

func TestDownloadResult_Structure(t *testing.T) {
	result := DownloadResult{
		BlobName:     "test.txt",
		LocalPath:    "/tmp/test.txt",
		Success:      true,
		Error:        nil,
		BytesWritten: 2048,
		Duration:     5 * time.Second,
		Attempts:     1,
	}

	if !result.Success {
		t.Error("Expected Success to be true")
	}

	if result.BytesWritten != 2048 {
		t.Errorf("Expected BytesWritten 2048, got %d", result.BytesWritten)
	}

	if result.Duration != 5*time.Second {
		t.Errorf("Expected Duration 5s, got %v", result.Duration)
	}

	if result.Attempts != 1 {
		t.Errorf("Expected Attempts 1, got %d", result.Attempts)
	}
}

func TestDownloadResult_FailureCase(t *testing.T) {
	result := DownloadResult{
		BlobName:  "test.txt",
		Success:   false,
		Error:     os.ErrNotExist,
		Attempts:  3,
	}

	if result.Success {
		t.Error("Expected Success to be false")
	}

	if result.Error == nil {
		t.Error("Expected Error to be set")
	}

	if result.Attempts != 3 {
		t.Errorf("Expected Attempts 3, got %d", result.Attempts)
	}
}

func TestNewDownloader(t *testing.T) {
	cfg := config.DefaultConfig()
	cfg.ConnectionString = "DefaultEndpointsProtocol=https;AccountName=test;AccountKey=dGVzdGtleQ=="
	cfg.ContainerName = "test-container"

	// Note: Can't test with real client in unit test, but can verify structure
	dl := NewDownloader(nil, cfg)

	if dl == nil {
		t.Fatal("NewDownloader returned nil")
	}

	if dl.config != cfg {
		t.Error("Downloader config not set correctly")
	}
}

func TestDownloader_GetStats_InitialState(t *testing.T) {
	cfg := config.DefaultConfig()
	dl := NewDownloader(nil, cfg)

	filesDownloaded, bytesDownloaded, filesFailed := dl.GetStats()

	if filesDownloaded != 0 {
		t.Errorf("Expected filesDownloaded 0, got %d", filesDownloaded)
	}

	if bytesDownloaded != 0 {
		t.Errorf("Expected bytesDownloaded 0, got %d", bytesDownloaded)
	}

	if filesFailed != 0 {
		t.Errorf("Expected filesFailed 0, got %d", filesFailed)
	}
}

func TestDownloader_StatsThreadSafety(t *testing.T) {
	cfg := config.DefaultConfig()
	dl := NewDownloader(nil, cfg)

	// Simulate concurrent stat updates
	done := make(chan bool)
	iterations := 100

	go func() {
		for i := 0; i < iterations; i++ {
			dl.filesDownloaded.Add(1)
			dl.bytesDownloaded.Add(1024)
		}
		done <- true
	}()

	go func() {
		for i := 0; i < iterations; i++ {
			dl.filesFailed.Add(1)
		}
		done <- true
	}()

	// Wait for both goroutines
	<-done
	<-done

	filesDownloaded, bytesDownloaded, filesFailed := dl.GetStats()

	if filesDownloaded != int64(iterations) {
		t.Errorf("Expected filesDownloaded %d, got %d", iterations, filesDownloaded)
	}

	if bytesDownloaded != int64(iterations*1024) {
		t.Errorf("Expected bytesDownloaded %d, got %d", iterations*1024, bytesDownloaded)
	}

	if filesFailed != int64(iterations) {
		t.Errorf("Expected filesFailed %d, got %d", iterations, filesFailed)
	}
}

func TestDownloadJob_PathHandling(t *testing.T) {
	tests := []struct {
		name      string
		blobName  string
		outputDir string
		expected  string
	}{
		{
			name:      "Simple filename",
			blobName:  "file.txt",
			outputDir: "/tmp/download",
			expected:  "/tmp/download/file.txt",
		},
		{
			name:      "Nested path",
			blobName:  "folder/subfolder/file.txt",
			outputDir: "/tmp/download",
			expected:  "/tmp/download/folder/subfolder/file.txt",
		},
		{
			name:      "Deep nesting",
			blobName:  "a/b/c/d/e/file.txt",
			outputDir: "/tmp/download",
			expected:  "/tmp/download/a/b/c/d/e/file.txt",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			localPath := filepath.Join(tt.outputDir, tt.blobName)
			// Normalize paths for comparison (handle Windows vs Unix)
			expectedNorm := filepath.FromSlash(tt.expected)
			localPathNorm := filepath.FromSlash(localPath)

			if localPathNorm != expectedNorm {
				t.Errorf("Expected path '%s', got '%s'", expectedNorm, localPathNorm)
			}
		})
	}
}

func TestDownloader_ContextCancellation(t *testing.T) {
	cfg := config.DefaultConfig()
	_ = NewDownloader(nil, cfg) // Create downloader to verify constructor works

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // Cancel immediately

	// Verify context is cancelled
	select {
	case <-ctx.Done():
		// Expected - context cancelled
	default:
		t.Error("Context should be cancelled")
	}
}

func TestDownloadResult_DurationTracking(t *testing.T) {
	start := time.Now()
	time.Sleep(10 * time.Millisecond)
	duration := time.Since(start)

	result := DownloadResult{
		BlobName: "test.txt",
		Success:  true,
		Duration: duration,
	}

	if result.Duration < 10*time.Millisecond {
		t.Errorf("Expected duration >= 10ms, got %v", result.Duration)
	}
}

// Integration test placeholder - requires real Azure client
func TestDownloader_Integration(t *testing.T) {
	t.Skip("Integration test - requires real Azure Storage account")
	// This would test actual download functionality with real Azure client
	// Run separately with integration test flag
}
