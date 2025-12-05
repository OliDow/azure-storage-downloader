package downloader

import (
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore"
)

// IsRetryableError checks if an error should trigger a retry
func IsRetryableError(err error) bool {
	if err == nil {
		return false
	}

	// Check for Azure response errors with status codes
	var respErr *azcore.ResponseError
	if errors.As(err, &respErr) {
		switch respErr.StatusCode {
		case http.StatusServiceUnavailable,    // 503
		     http.StatusInternalServerError,   // 500
		     http.StatusTooManyRequests,       // 429
		     http.StatusRequestTimeout:        // 408
			return true
		}
	}

	// Network errors are generally retryable
	return errors.Is(err, &azcore.ResponseError{})
}

// CalculateBackoff returns the wait duration for a given retry attempt
func CalculateBackoff(attempt int) time.Duration {
	// Exponential backoff: 1s, 2s, 4s, 8s, 16s...
	// Cap at 30 seconds
	backoff := time.Duration(1<<uint(attempt-1)) * time.Second
	maxBackoff := 30 * time.Second

	if backoff > maxBackoff {
		return maxBackoff
	}
	return backoff
}

// RetryableError wraps an error with retry information
type RetryableError struct {
	Err     error
	Attempt int
}

func (r *RetryableError) Error() string {
	return fmt.Sprintf("attempt %d: %v", r.Attempt, r.Err)
}
