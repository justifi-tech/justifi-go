//go:build unit
// +build unit

package errors

import (
	"testing"
)

func TestAPIError_Error(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		apiError *APIError
		expected string
	}{
		{
			name: "error with details",
			apiError: &APIError{
				StatusCode: 400,
				ErrorCode:  "card_declined",
				Message:    "Your card was declined.",
				Details:    "Insufficient funds",
			},
			expected: "card_declined: Your card was declined. - Insufficient funds",
		},
		{
			name: "error without details",
			apiError: &APIError{
				StatusCode: 401,
				ErrorCode:  "unauthorized",
				Message:    "Invalid API key",
			},
			expected: "unauthorized: Invalid API key",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt := tt
			t.Parallel()
			if got := tt.apiError.Error(); got != tt.expected {
				t.Errorf("APIError.Error() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestAPIError_IsCardDeclined(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		apiError *APIError
		expected bool
	}{
		{
			name: "card declined error",
			apiError: &APIError{
				ErrorCode: "card_declined",
			},
			expected: true,
		},
		{
			name: "other error",
			apiError: &APIError{
				ErrorCode: "insufficient_funds",
			},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt := tt
			t.Parallel()
			if got := tt.apiError.IsCardDeclined(); got != tt.expected {
				t.Errorf("APIError.IsCardDeclined() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestAPIError_IsInsufficientFunds(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		apiError *APIError
		expected bool
	}{
		{
			name: "insufficient funds error",
			apiError: &APIError{
				ErrorCode: "insufficient_funds",
			},
			expected: true,
		},
		{
			name: "other error",
			apiError: &APIError{
				ErrorCode: "card_declined",
			},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt := tt
			t.Parallel()
			if got := tt.apiError.IsInsufficientFunds(); got != tt.expected {
				t.Errorf("APIError.IsInsufficientFunds() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestAPIError_IsExpiredCard(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		apiError *APIError
		expected bool
	}{
		{
			name: "expired card error",
			apiError: &APIError{
				ErrorCode: "expired_card",
			},
			expected: true,
		},
		{
			name: "other error",
			apiError: &APIError{
				ErrorCode: "card_declined",
			},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt := tt
			t.Parallel()
			if got := tt.apiError.IsExpiredCard(); got != tt.expected {
				t.Errorf("APIError.IsExpiredCard() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestAPIError_IsInvalidCVC(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		apiError *APIError
		expected bool
	}{
		{
			name: "invalid CVC error",
			apiError: &APIError{
				ErrorCode: "invalid_cvc",
			},
			expected: true,
		},
		{
			name: "other error",
			apiError: &APIError{
				ErrorCode: "card_declined",
			},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt := tt
			t.Parallel()
			if got := tt.apiError.IsInvalidCVC(); got != tt.expected {
				t.Errorf("APIError.IsInvalidCVC() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestAPIError_IsRetryable(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		statusCode int
		expected   bool
	}{
		{
			name:       "500 error is retryable",
			statusCode: 500,
			expected:   true,
		},
		{
			name:       "502 error is retryable",
			statusCode: 502,
			expected:   true,
		},
		{
			name:       "503 error is retryable",
			statusCode: 503,
			expected:   true,
		},
		{
			name:       "400 error is not retryable",
			statusCode: 400,
			expected:   false,
		},
		{
			name:       "404 error is not retryable",
			statusCode: 404,
			expected:   false,
		},
		{
			name:       "429 error is not retryable",
			statusCode: 429,
			expected:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt := tt
			t.Parallel()
			apiError := &APIError{
				StatusCode: tt.statusCode,
			}
			if got := apiError.IsRetryable(); got != tt.expected {
				t.Errorf("APIError.IsRetryable() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestAPIError_IsClientError(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		statusCode int
		expected   bool
	}{
		{
			name:       "400 is client error",
			statusCode: 400,
			expected:   true,
		},
		{
			name:       "404 is client error",
			statusCode: 404,
			expected:   true,
		},
		{
			name:       "429 is client error",
			statusCode: 429,
			expected:   true,
		},
		{
			name:       "499 is client error",
			statusCode: 499,
			expected:   true,
		},
		{
			name:       "500 is not client error",
			statusCode: 500,
			expected:   false,
		},
		{
			name:       "200 is not client error",
			statusCode: 200,
			expected:   false,
		},
		{
			name:       "300 is not client error",
			statusCode: 300,
			expected:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt := tt
			t.Parallel()
			apiError := &APIError{
				StatusCode: tt.statusCode,
			}
			if got := apiError.IsClientError(); got != tt.expected {
				t.Errorf("APIError.IsClientError() = %v, want %v", got, tt.expected)
			}
		})
	}
}
