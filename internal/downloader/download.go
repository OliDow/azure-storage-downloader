package downloader

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"

	"azure-downloader/internal/config"
	"azure-downloader/internal/enumerator"

	"github.com/Azure/azure-sdk-for-go/sdk/storage/azblob"
)

// DownloadJob represents a single blob download task
type DownloadJob struct {
	BlobName  string
	Size      int64
	LocalPath string
}

// DownloadResult contains the result of a download operation
type DownloadResult struct {
	BlobName     string
	LocalPath    string
	Success      bool
	Error        error
	BytesWritten int64
	Duration     time.Duration
	Attempts     int
}

// Downloader manages the download process
type Downloader struct {
	client *azblob.Client
	config *config.Config

	// Statistics
	filesDownloaded atomic.Int64
	bytesDownloaded atomic.Int64
	filesFailed     atomic.Int64
}

// NewDownloader creates a new Downloader instance
func NewDownloader(client *azblob.Client, cfg *config.Config) *Downloader {
	return &Downloader{
		client: client,
		config: cfg,
	}
}

// DownloadContainer downloads all blobs from a container using a worker pool
func (d *Downloader) DownloadContainer(ctx context.Context, blobs []enumerator.BlobInfo, progressChan chan<- DownloadResult) error {
	// Create buffered job channel
	jobs := make(chan DownloadJob, len(blobs))
	results := make(chan DownloadResult, len(blobs))

	// Start worker pool
	var wg sync.WaitGroup
	for i := 0; i < d.config.Workers; i++ {
		wg.Add(1)
		go d.worker(ctx, &wg, jobs, results)
	}

	// Forward results to progress channel in separate goroutine
	go func() {
		for result := range results {
			if progressChan != nil {
				progressChan <- result
			}
		}
	}()

	// Queue all jobs
	for _, blob := range blobs {
		localPath := filepath.Join(d.config.OutputDir, blob.Name)
		jobs <- DownloadJob{
			BlobName:  blob.Name,
			Size:      blob.Size,
			LocalPath: localPath,
		}
	}
	close(jobs)

	// Wait for all workers to complete
	wg.Wait()
	close(results)

	return nil
}

// worker processes download jobs from the queue
func (d *Downloader) worker(ctx context.Context, wg *sync.WaitGroup, jobs <-chan DownloadJob, results chan<- DownloadResult) {
	defer wg.Done()

	for job := range jobs {
		result := d.downloadWithRetry(ctx, job)
		results <- result

		if result.Success {
			d.filesDownloaded.Add(1)
			d.bytesDownloaded.Add(result.BytesWritten)
		} else {
			d.filesFailed.Add(1)
		}
	}
}

// downloadWithRetry attempts to download a blob with retry logic
func (d *Downloader) downloadWithRetry(ctx context.Context, job DownloadJob) DownloadResult {
	var lastErr error
	startTime := time.Now()

	for attempt := 1; attempt <= d.config.RetryAttempts+1; attempt++ {
		result := d.downloadBlob(ctx, job)

		if result.Success {
			result.Duration = time.Since(startTime)
			result.Attempts = attempt
			return result
		}

		lastErr = result.Error

		// Check if error is retryable
		if attempt <= d.config.RetryAttempts && IsRetryableError(lastErr) {
			backoff := CalculateBackoff(attempt)
			if d.config.Verbose {
				fmt.Printf("Retrying %s after %v (attempt %d/%d)\n",
					job.BlobName, backoff, attempt, d.config.RetryAttempts+1)
			}
			time.Sleep(backoff)
			continue
		}

		// Non-retryable error or max retries exceeded
		return DownloadResult{
			BlobName:  job.BlobName,
			LocalPath: job.LocalPath,
			Success:   false,
			Error:     lastErr,
			Duration:  time.Since(startTime),
			Attempts:  attempt,
		}
	}

	return DownloadResult{
		BlobName:  job.BlobName,
		LocalPath: job.LocalPath,
		Success:   false,
		Error:     fmt.Errorf("max retries exceeded: %w", lastErr),
		Duration:  time.Since(startTime),
		Attempts:  d.config.RetryAttempts + 1,
	}
}

// downloadBlob downloads a single blob to disk
func (d *Downloader) downloadBlob(ctx context.Context, job DownloadJob) DownloadResult {
	// Check if file already exists
	if !d.config.Overwrite {
		if _, err := os.Stat(job.LocalPath); err == nil {
			if d.config.Verbose {
				fmt.Printf("Skipping existing file: %s\n", job.BlobName)
			}
			return DownloadResult{
				BlobName:     job.BlobName,
				LocalPath:    job.LocalPath,
				Success:      true,
				BytesWritten: job.Size,
			}
		}
	}

	// Create directory structure
	dir := filepath.Dir(job.LocalPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return DownloadResult{
			BlobName:  job.BlobName,
			LocalPath: job.LocalPath,
			Success:   false,
			Error:     fmt.Errorf("failed to create directory: %w", err),
		}
	}

	// Create output file
	file, err := os.Create(job.LocalPath)
	if err != nil {
		return DownloadResult{
			BlobName:  job.BlobName,
			LocalPath: job.LocalPath,
			Success:   false,
			Error:     fmt.Errorf("failed to create file: %w", err),
		}
	}
	defer file.Close()

	// Download blob using DownloadFile with chunking
	_, err = d.client.DownloadFile(ctx, d.config.ContainerName, job.BlobName, file, &azblob.DownloadFileOptions{
		BlockSize:   d.config.BlockSize,
		Concurrency: uint16(d.config.Concurrency),
	})

	if err != nil {
		// Clean up partial file on error
		os.Remove(job.LocalPath)
		return DownloadResult{
			BlobName:  job.BlobName,
			LocalPath: job.LocalPath,
			Success:   false,
			Error:     fmt.Errorf("download failed: %w", err),
		}
	}

	return DownloadResult{
		BlobName:     job.BlobName,
		LocalPath:    job.LocalPath,
		Success:      true,
		BytesWritten: job.Size,
	}
}

// GetStats returns download statistics
func (d *Downloader) GetStats() (filesDownloaded, bytesDownloaded, filesFailed int64) {
	return d.filesDownloaded.Load(), d.bytesDownloaded.Load(), d.filesFailed.Load()
}
