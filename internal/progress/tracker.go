package progress

import (
	"fmt"
	"strings"
	"sync/atomic"
	"time"

	"azure-downloader/internal/downloader"

	"github.com/schollz/progressbar/v3"
)

// Tracker manages progress reporting for downloads
type Tracker struct {
	totalFiles    int64
	totalBytes    int64
	processedFiles atomic.Int64
	processedBytes atomic.Int64
	failedFiles   atomic.Int64

	bar       *progressbar.ProgressBar
	startTime time.Time
}

// NewTracker creates a new progress tracker
func NewTracker(totalFiles int64, totalBytes int64) *Tracker {
	bar := progressbar.NewOptions64(
		totalBytes,
		progressbar.OptionSetDescription("Downloading"),
		progressbar.OptionSetWriter(nil),
		progressbar.OptionShowBytes(true),
		progressbar.OptionSetWidth(40),
		progressbar.OptionThrottle(100*time.Millisecond),
		progressbar.OptionShowCount(),
		progressbar.OptionOnCompletion(func() {
			fmt.Println()
		}),
		progressbar.OptionSpinnerType(14),
		progressbar.OptionFullWidth(),
		progressbar.OptionSetRenderBlankState(true),
	)

	return &Tracker{
		totalFiles: totalFiles,
		totalBytes: totalBytes,
		bar:        bar,
		startTime:  time.Now(),
	}
}

// Update processes a download result and updates progress
func (t *Tracker) Update(result downloader.DownloadResult) {
	if result.Success {
		t.processedFiles.Add(1)
		t.processedBytes.Add(result.BytesWritten)
		t.bar.Add64(result.BytesWritten)
	} else {
		t.failedFiles.Add(1)
		t.processedFiles.Add(1)
	}
}

// PrintSummary displays final download statistics
func (t *Tracker) PrintSummary() {
	duration := time.Since(t.startTime)
	processed := t.processedFiles.Load()
	downloaded := t.processedBytes.Load()
	failed := t.failedFiles.Load()
	successful := processed - failed

	fmt.Println("\n" + strings.Repeat("=", 60))
	fmt.Println("Download Summary")
	fmt.Println(strings.Repeat("=", 60))
	fmt.Printf("Total files:      %d\n", t.totalFiles)
	fmt.Printf("Downloaded:       %d (%.2f MB)\n", successful, float64(downloaded)/(1024*1024))
	fmt.Printf("Failed:           %d\n", failed)
	fmt.Printf("Duration:         %v\n", duration.Round(time.Second))

	if duration.Seconds() > 0 {
		throughput := float64(downloaded) / duration.Seconds() / (1024 * 1024)
		fmt.Printf("Avg throughput:   %.2f MB/s\n", throughput)
	}

	fmt.Println(strings.Repeat("=", 60))
}
