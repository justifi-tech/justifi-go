// Package errors provides common error types used throughout the JustiFi SDK.
package errors

import "fmt"

// APIError represents an error from the JustiFi API
type APIError struct {
	StatusCode int    `json:"status_code"`
	ErrorCode  string `json:"error_code"`
	Message    string `json:"message"`
	Details    string `json:"details,omitempty"`
}

// Error implements the error interface
func (e *APIError) Error() string {
	if e.Details != "" {
		return fmt.Sprintf("%s: %s - %s", e.ErrorCode, e.Message, e.Details)
	}
	return fmt.Sprintf("%s: %s", e.ErrorCode, e.Message)
}

// IsRetryable returns true if the error should be retried (5XX errors)
func (e *APIError) IsRetryable() bool {
	return e.StatusCode >= 500
}

// IsClientError returns true if the error is a client error (4XX)
func (e *APIError) IsClientError() bool {
	return e.StatusCode >= 400 && e.StatusCode < 500
}

// IsCardDeclined returns true if the error is a card declined error
func (e *APIError) IsCardDeclined() bool {
	return e.ErrorCode == "card_declined"
}

// IsInsufficientFunds returns true if the error is insufficient funds
func (e *APIError) IsInsufficientFunds() bool {
	return e.ErrorCode == "insufficient_funds"
}

// IsExpiredCard returns true if the error is an expired card
func (e *APIError) IsExpiredCard() bool {
	return e.ErrorCode == "expired_card"
}

// IsInvalidCVC returns true if the error is an invalid CVC
func (e *APIError) IsInvalidCVC() bool {
	return e.ErrorCode == "invalid_cvc"
}
