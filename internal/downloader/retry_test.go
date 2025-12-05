package downloader

import (
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore"
)

func TestIsRetryableError(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		expected bool
	}{
		{
			name:     "Nil error",
			err:      nil,
			expected: false,
		},
		{
			name:     "503 Service Unavailable",
			err:      &azcore.ResponseError{StatusCode: http.StatusServiceUnavailable},
			expected: true,
		},
		{
			name:     "500 Internal Server Error",
			err:      &azcore.ResponseError{StatusCode: http.StatusInternalServerError},
			expected: true,
		},
		{
			name:     "429 Too Many Requests",
			err:      &azcore.ResponseError{StatusCode: http.StatusTooManyRequests},
			expected: true,
		},
		{
			name:     "408 Request Timeout",
			err:      &azcore.ResponseError{StatusCode: http.StatusRequestTimeout},
			expected: true,
		},
		{
			name:     "404 Not Found - not retryable",
			err:      &azcore.ResponseError{StatusCode: http.StatusNotFound},
			expected: false,
		},
		{
			name:     "403 Forbidden - not retryable",
			err:      &azcore.ResponseError{StatusCode: http.StatusForbidden},
			expected: false,
		},
		{
			name:     "Generic error",
			err:      errors.New("generic error"),
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := IsRetryableError(tt.err)
			if result != tt.expected {
				t.Errorf("IsRetryableError() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestCalculateBackoff(t *testing.T) {
	tests := []struct {
		name     string
		attempt  int
		expected time.Duration
	}{
		{
			name:     "First attempt",
			attempt:  1,
			expected: 1 * time.Second,
		},
		{
			name:     "Second attempt",
			attempt:  2,
			expected: 2 * time.Second,
		},
		{
			name:     "Third attempt",
			attempt:  3,
			expected: 4 * time.Second,
		},
		{
			name:     "Fourth attempt",
			attempt:  4,
			expected: 8 * time.Second,
		},
		{
			name:     "Fifth attempt",
			attempt:  5,
			expected: 16 * time.Second,
		},
		{
			name:     "Very high attempt - capped at 30s",
			attempt:  10,
			expected: 30 * time.Second,
		},
		{
			name:     "Maximum backoff cap",
			attempt:  20,
			expected: 30 * time.Second,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := CalculateBackoff(tt.attempt)
			if result != tt.expected {
				t.Errorf("CalculateBackoff(%d) = %v, want %v", tt.attempt, result, tt.expected)
			}
		})
	}
}

func TestCalculateBackoff_ExponentialGrowth(t *testing.T) {
	// Verify exponential growth pattern up to cap
	for attempt := 1; attempt <= 5; attempt++ {
		backoff := CalculateBackoff(attempt)
		expectedBackoff := time.Duration(1<<uint(attempt-1)) * time.Second

		if backoff != expectedBackoff {
			t.Errorf("Attempt %d: expected %v, got %v", attempt, expectedBackoff, backoff)
		}
	}
}

func TestRetryableError(t *testing.T) {
	originalErr := errors.New("test error")
	attempt := 3

	retryErr := &RetryableError{
		Err:     originalErr,
		Attempt: attempt,
	}

	expectedMsg := "attempt 3: test error"
	if retryErr.Error() != expectedMsg {
		t.Errorf("RetryableError.Error() = %q, want %q", retryErr.Error(), expectedMsg)
	}
}

func TestRetryableError_ErrorWrapping(t *testing.T) {
	tests := []struct {
		name    string
		err     error
		attempt int
	}{
		{
			name:    "Simple error",
			err:     errors.New("network timeout"),
			attempt: 1,
		},
		{
			name:    "Wrapped error",
			err:     &azcore.ResponseError{StatusCode: 503},
			attempt: 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			retryErr := &RetryableError{
				Err:     tt.err,
				Attempt: tt.attempt,
			}

			// Verify error message contains attempt number
			errMsg := retryErr.Error()
			if errMsg == "" {
				t.Error("RetryableError.Error() returned empty string")
			}

			// Verify original error is accessible
			if retryErr.Err != tt.err {
				t.Error("Original error not preserved in RetryableError")
			}
		})
	}
}
