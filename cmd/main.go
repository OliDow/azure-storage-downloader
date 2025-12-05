package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"azure-downloader/internal/client"
	"azure-downloader/internal/config"
	"azure-downloader/internal/downloader"
	"azure-downloader/internal/enumerator"
	"azure-downloader/internal/progress"

	"github.com/spf13/cobra"
)

var cfg *config.Config

var rootCmd = &cobra.Command{
	Use:   "azure-downloader",
	Short: "Download Azure Storage container contents to local filesystem",
	Long: `Azure Downloader is a fast, concurrent tool for downloading entire
Azure Storage containers to your local filesystem.

It supports resumable downloads, retry logic, and configurable parallelism
to optimize throughput for your network and storage conditions.`,
	RunE: run,
}

func init() {
	cfg = config.DefaultConfig()

	rootCmd.Flags().StringVarP(&cfg.ConnectionString, "connection-string", "c", "", "Azure Storage connection string (required)")
	rootCmd.Flags().StringVarP(&cfg.ContainerName, "container", "n", "", "Container name to download (required)")
	rootCmd.Flags().StringVarP(&cfg.OutputDir, "output", "o", cfg.OutputDir, "Output directory for downloaded files")
	rootCmd.Flags().IntVarP(&cfg.Workers, "workers", "w", cfg.Workers, "Number of concurrent download workers")
	rootCmd.Flags().IntVar(&cfg.Concurrency, "concurrency", cfg.Concurrency, "Per-file chunk concurrency")
	rootCmd.Flags().Int64Var(&cfg.BlockSize, "block-size", cfg.BlockSize, "Download block size in bytes")
	rootCmd.Flags().IntVarP(&cfg.RetryAttempts, "retries", "r", cfg.RetryAttempts, "Number of retry attempts for failed downloads")
	rootCmd.Flags().BoolVar(&cfg.DryRun, "dry-run", cfg.DryRun, "List files without downloading")
	rootCmd.Flags().BoolVar(&cfg.Overwrite, "overwrite", cfg.Overwrite, "Overwrite existing files")
	rootCmd.Flags().StringVarP(&cfg.Prefix, "prefix", "p", cfg.Prefix, "Only download blobs with this prefix")
	rootCmd.Flags().BoolVarP(&cfg.Verbose, "verbose", "v", cfg.Verbose, "Verbose output")

	rootCmd.MarkFlagRequired("connection-string")
	rootCmd.MarkFlagRequired("container")
}

func run(cmd *cobra.Command, args []string) error {
	// Validate configuration
	if err := cfg.Validate(); err != nil {
		return fmt.Errorf("configuration error: %w", err)
	}

	// Create Azure client
	azClient, err := client.NewAzureBlobClient(cfg.ConnectionString)
	if err != nil {
		return err
	}

	// Setup context with cancellation
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Handle Ctrl+C gracefully
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-sigChan
		fmt.Println("\n\nReceived interrupt signal, cancelling downloads...")
		cancel()
	}()

	// Enumerate blobs
	fmt.Printf("Enumerating blobs in container '%s'...\n", cfg.ContainerName)
	blobs, totalSize, err := enumerator.EnumerateBlobs(ctx, azClient, cfg.ContainerName, cfg.Prefix)
	if err != nil {
		return fmt.Errorf("failed to enumerate blobs: %w", err)
	}

	if len(blobs) == 0 {
		fmt.Println("No blobs found in container")
		return nil
	}

	fmt.Printf("Found %d blobs (%.2f MB total)\n\n", len(blobs), float64(totalSize)/(1024*1024))

	// Dry run mode - just list files
	if cfg.DryRun {
		fmt.Println("Dry run mode - files to be downloaded:")
		for i, blob := range blobs {
			fmt.Printf("  %d. %s (%.2f MB)\n", i+1, blob.Name, float64(blob.Size)/(1024*1024))
			if i >= 19 {
				fmt.Printf("  ... and %d more files\n", len(blobs)-20)
				break
			}
		}
		return nil
	}

	// Create progress tracker
	tracker := progress.NewTracker(int64(len(blobs)), totalSize)

	// Create downloader
	dl := downloader.NewDownloader(azClient, cfg)

	// Channel to receive download results
	progressChan := make(chan downloader.DownloadResult, len(blobs))

	// Start progress tracking goroutine
	go func() {
		for result := range progressChan {
			tracker.Update(result)
			if !result.Success && cfg.Verbose {
				fmt.Printf("\nFailed to download %s: %v\n", result.BlobName, result.Error)
			}
		}
	}()

	// Start download
	fmt.Printf("Starting download with %d workers...\n", cfg.Workers)
	if err := dl.DownloadContainer(ctx, blobs, progressChan); err != nil {
		return fmt.Errorf("download failed: %w", err)
	}

	// Print summary
	tracker.PrintSummary()

	// Check if any downloads failed
	filesDownloaded, _, filesFailed := dl.GetStats()
	if filesFailed > 0 {
		fmt.Printf("\nWarning: %d file(s) failed to download\n", filesFailed)
		return fmt.Errorf("%d download failures", filesFailed)
	}

	fmt.Printf("\nSuccessfully downloaded %d files to %s\n", filesDownloaded, cfg.OutputDir)
	return nil
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
