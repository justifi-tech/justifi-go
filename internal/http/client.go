// Package http provides HTTP client functionality for the JustiFi API.
//
// This package wraps Go's standard HTTP client with JustiFi-specific
// functionality including automatic authentication, request/response
// handling, and error parsing.
package http

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"math/rand"
	"net/http"
	"time"

	"github.com/justifi-tech/justifi-go/internal/auth"
	"github.com/justifi-tech/justifi-go/internal/errors"
)

// Client wraps the HTTP client with JustiFi-specific functionality
type Client struct {
	httpClient  *http.Client
	baseURL     string
	authManager *auth.Manager
	maxRetries  int
	baseDelay   time.Duration
	maxDelay    time.Duration
}

// NewClient creates a new HTTP client wrapper with default retry settings
func NewClient(httpClient *http.Client, baseURL string, authManager *auth.Manager) *Client {
	return &Client{
		httpClient:  httpClient,
		baseURL:     baseURL,
		authManager: authManager,
		maxRetries:  3,
		baseDelay:   100 * time.Millisecond,
		maxDelay:    5 * time.Second,
	}
}

// RequestOptions holds options for making HTTP requests
type RequestOptions struct {
	SubAccountID   string
	IdempotencyKey string
}

// DoRequest performs an authenticated HTTP request with retry logic
func (c *Client) DoRequest(ctx context.Context, method, path string, body interface{}, result interface{}, opts *RequestOptions) error {
	return c.doRequestWithRetries(ctx, method, path, body, result, opts, 0)
}

// doRequestWithRetries performs the actual HTTP request with retry logic
func (c *Client) doRequestWithRetries(ctx context.Context, method, path string, body interface{}, result interface{}, opts *RequestOptions, attempt int) error {
	// Get access token
	token, err := c.authManager.GetToken(ctx)
	if err != nil {
		return fmt.Errorf("failed to get access token: %w", err)
	}

	// Prepare request body
	var bodyReader io.Reader
	if body != nil {
		jsonData, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("failed to marshal request body: %w", err)
		}
		bodyReader = bytes.NewReader(jsonData)
	}

	// Create HTTP request
	url := fmt.Sprintf("%s/v1%s", c.baseURL, path)
	req, err := http.NewRequestWithContext(ctx, method, url, bodyReader)
	if err != nil {
		return fmt.Errorf("failed to create HTTP request: %w", err)
	}

	// Set headers
	req.Header.Set("Authorization", "Bearer "+token)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	// Set optional headers
	if opts != nil {
		if opts.SubAccountID != "" {
			req.Header.Set("Sub-Account", opts.SubAccountID)
		}
		if opts.IdempotencyKey != "" {
			req.Header.Set("Idempotency-Key", opts.IdempotencyKey)
		}
	}

	// Execute request
	resp, err := c.httpClient.Do(req)
	if err != nil {
		// Retry on network errors
		if attempt < c.maxRetries {
			if waitErr := c.waitWithBackoff(ctx, attempt); waitErr != nil {
				return fmt.Errorf("HTTP request failed: %w", err)
			}
			return c.doRequestWithRetries(ctx, method, path, body, result, opts, attempt+1)
		}
		return fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	// Read response body
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read response body: %w", err)
	}

	// Handle error responses
	if resp.StatusCode >= 400 {
		apiErr := c.parseAPIError(resp.StatusCode, respBody)
		// Retry on 5xx errors if we haven't exhausted retries
		if resp.StatusCode >= 500 && attempt < c.maxRetries {
			if waitErr := c.waitWithBackoff(ctx, attempt); waitErr != nil {
				return apiErr
			}
			return c.doRequestWithRetries(ctx, method, path, body, result, opts, attempt+1)
		}
		return apiErr
	}

	// Parse success response
	if result != nil && len(respBody) > 0 {
		if err := json.Unmarshal(respBody, result); err != nil {
			return fmt.Errorf("failed to unmarshal response: %w", err)
		}
	}

	return nil
}

// waitWithBackoff implements exponential backoff with jitter
func (c *Client) waitWithBackoff(ctx context.Context, attempt int) error {
	if attempt <= 0 {
		return nil
	}

	// Calculate exponential backoff: baseDelay * 2^(attempt-1)
	delay := time.Duration(float64(c.baseDelay) * math.Pow(2, float64(attempt-1)))

	// Cap at maxDelay
	if delay > c.maxDelay {
		delay = c.maxDelay
	}

	// Add jitter (±25%)
	jitter := time.Duration(float64(delay) * 0.25 * (2*rand.Float64() - 1))
	delay += jitter

	// Ensure minimum delay
	if delay < c.baseDelay {
		delay = c.baseDelay
	}

	select {
	case <-time.After(delay):
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// parseAPIError creates an APIError from the response
func (c *Client) parseAPIError(statusCode int, body []byte) error {
	var apiErr struct {
		ErrorCode string `json:"error_code"`
		Message   string `json:"message"`
		Details   string `json:"details"`
	}

	// Try to parse the error response
	if err := json.Unmarshal(body, &apiErr); err != nil {
		// If parsing fails, create a generic error
		return &errors.APIError{
			StatusCode: statusCode,
			ErrorCode:  "unknown_error",
			Message:    fmt.Sprintf("HTTP %d", statusCode),
			Details:    string(body),
		}
	}

	return &errors.APIError{
		StatusCode: statusCode,
		ErrorCode:  apiErr.ErrorCode,
		Message:    apiErr.Message,
		Details:    apiErr.Details,
	}
}
