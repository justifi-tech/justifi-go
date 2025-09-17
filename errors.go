package justifi

import (
	"errors"

	justifierrors "github.com/justifi-tech/justifi-go/internal/errors"
)

// Common configuration errors returned by the SDK.
// These errors indicate missing or invalid configuration when creating a new client.
var (
	// ErrMissingClientID is returned when the JUSTIFI_CLIENT_ID environment variable is not set
	// or empty when calling NewFromEnv().
	ErrMissingClientID = errors.New("missing JUSTIFI_CLIENT_ID environment variable")
	// ErrMissingSecretToken is returned when the JUSTIFI_SECRET_TOKEN environment variable is not set
	// or empty when calling NewFromEnv().
	ErrMissingSecretToken = errors.New("missing JUSTIFI_SECRET_TOKEN environment variable")
)

// APIError is an alias to the internal API error type for public use.
// This type represents errors returned by the JustiFi API, containing structured
// error information including error codes, messages, and additional context.
// Use type assertion to check for API-specific errors:
//
//	if apiErr, ok := err.(*justifi.APIError); ok {
//	    fmt.Printf("API Error: %s (Code: %s)\n", apiErr.Message, apiErr.Code)
//	}
type APIError = justifierrors.APIError
