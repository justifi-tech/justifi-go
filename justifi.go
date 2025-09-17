// Package justifi provides a Go SDK for the JustiFi payment processing API.
//
// This package offers a simple, type-safe interface for interacting with JustiFi's
// payment services, including creating payments, listing transactions, and processing refunds.
//
// Basic usage:
//
//	client, err := justifi.NewFromEnv()
//	if err != nil {
//		log.Fatal(err)
//	}
//
//	payment, err := client.Payment().Create(ctx, &justifi.PaymentRequest{
//		PaymentMethodToken: "pm_token",
//		Amount:             2000,
//		Currency:           "usd",
//	}, "sub_account_id", "idempotency_key")
package justifi

import (
	"net/http"
	"os"

	"github.com/justifi-tech/justifi-go/internal/auth"
	internalhttp "github.com/justifi-tech/justifi-go/internal/http"
)

const (
	// BaseURL is the production JustiFi API base URL.
	// All API requests are made to this endpoint.
	BaseURL = "https://api.justifi.ai"
)

// Client represents the main JustiFi API client.
// It provides access to all JustiFi services and handles authentication,
// HTTP communication, and request/response processing.
type Client struct {
	// clientID is the JustiFi client identifier for authentication
	clientID string
	// secretToken is the JustiFi secret token for authentication
	secretToken string
	// httpClient is the underlying HTTP client used for API requests
	httpClient *http.Client
	// authManager handles OAuth token management and authentication
	authManager *auth.Manager
	// httpWrapper provides HTTP request/response handling with authentication
	httpWrapper *internalhttp.Client
}

// New creates a new JustiFi client with the default HTTP client.
// This is the simplest way to create a client when you don't need custom HTTP settings.
//
// Parameters:
//   - clientID: Your JustiFi client ID from the dashboard
//   - secretToken: Your JustiFi secret token from the dashboard
//
// Returns a configured Client ready to make API calls.
func New(clientID, secretToken string) *Client {
	return NewWithHTTPClient(clientID, secretToken, http.DefaultClient)
}

// NewWithHTTPClient creates a new JustiFi client with a custom HTTP client.
// Use this when you need to configure timeouts, proxies, TLS settings, or other HTTP options.
//
// Parameters:
//   - clientID: Your JustiFi client ID from the dashboard
//   - secretToken: Your JustiFi secret token from the dashboard
//   - httpClient: A configured *http.Client with your desired settings
//
// Returns a configured Client that will use the provided HTTP client for all requests.
func NewWithHTTPClient(clientID, secretToken string, httpClient *http.Client) *Client {
	authManager := auth.NewManager(clientID, secretToken, BaseURL, httpClient)
	httpWrapper := internalhttp.NewClient(httpClient, BaseURL, authManager)

	return &Client{
		clientID:    clientID,
		secretToken: secretToken,
		httpClient:  httpClient,
		authManager: authManager,
		httpWrapper: httpWrapper,
	}
}

// NewFromEnv creates a new JustiFi client using environment variables.
// This is the recommended way to initialize the client in production environments
// as it keeps credentials out of your source code.
//
// Required environment variables:
//   - JUSTIFI_CLIENT_ID: Your JustiFi client ID from the dashboard
//   - JUSTIFI_SECRET_TOKEN: Your JustiFi secret token from the dashboard
//
// Returns:
//   - *Client: A configured client ready to make API calls
//   - error: ErrMissingClientID or ErrMissingSecretToken if required environment variables are missing
//
// Example:
//
//	export JUSTIFI_CLIENT_ID="your_client_id"
//	export JUSTIFI_SECRET_TOKEN="your_secret_token"
//	client, err := justifi.NewFromEnv()
func NewFromEnv() (*Client, error) {
	clientID := os.Getenv("JUSTIFI_CLIENT_ID")
	if clientID == "" {
		return nil, ErrMissingClientID
	}

	secretToken := os.Getenv("JUSTIFI_SECRET_TOKEN")
	if secretToken == "" {
		return nil, ErrMissingSecretToken
	}

	return New(clientID, secretToken), nil
}

// Payment returns the payment service for performing payment operations.
// The payment service provides methods to create payments, retrieve payment details,
// list payments, and process refunds.
//
// Returns a *PaymentService that implements the PaymentOperations interface.
func (c *Client) Payment() *PaymentService {
	return &PaymentService{client: c}
}
