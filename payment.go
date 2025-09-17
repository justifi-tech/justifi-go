package justifi

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
	"time"

	internalhttp "github.com/justifi-tech/justifi-go/internal/http"
)

// PaymentService provides access to payment-related API endpoints.
// It handles payment creation, retrieval, listing, and refund operations.
// This service automatically handles authentication and request formatting.
type PaymentService struct {
	// client is the underlying JustiFi API client used for HTTP requests
	client *Client
}

// PaymentRequest represents the request to create a payment.
// All fields are required for successful payment creation.
type PaymentRequest struct {
	// PaymentMethodToken is the token representing the payment method to charge.
	// This token is typically obtained from JustiFi's tokenization process.
	PaymentMethodToken string `json:"payment_method_token"`
	// Amount is the payment amount in the smallest currency unit (e.g., cents for USD).
	// Must be greater than 0.
	Amount int64 `json:"amount"`
	// Currency is the three-letter ISO 4217 currency code (e.g., "usd", "eur").
	// Must be a valid ISO currency code.
	Currency string `json:"currency"`
}

// validate validates the payment request
func (pr *PaymentRequest) validate() error {
	if pr.PaymentMethodToken == "" {
		return fmt.Errorf("payment_method_token is required")
	}
	if pr.Amount <= 0 {
		return fmt.Errorf("amount must be greater than 0")
	}
	if pr.Currency == "" {
		return fmt.Errorf("currency is required")
	}
	// Basic currency code validation
	if len(pr.Currency) != 3 {
		return fmt.Errorf("currency must be a 3-letter ISO code")
	}
	return nil
}

// Payment represents a payment object returned by the JustiFi API.
// Contains all the details of a processed or processing payment.
type Payment struct {
	// ID is the unique identifier for the payment.
	ID string `json:"id"`
	// Amount is the payment amount in the smallest currency unit (e.g., cents).
	Amount int64 `json:"amount"`
	// Currency is the three-letter ISO 4217 currency code.
	Currency string `json:"currency"`
	// Status indicates the current state of the payment (e.g., "pending", "succeeded", "failed").
	Status string `json:"status"`
	// CreatedAt is the timestamp when the payment was initially created.
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt is the timestamp when the payment was last updated.
	UpdatedAt time.Time `json:"updated_at"`
}

// PaymentListParams represents parameters for listing payments.
// Supports both offset-based and cursor-based pagination.
// All fields are optional - if nil, default API behavior applies.
type PaymentListParams struct {
	// Limit specifies the maximum number of payments to return (1-100).
	// If nil, the API default limit is used.
	Limit *int `json:"limit,omitempty"`
	// Offset specifies the number of payments to skip before returning results.
	// Used for offset-based pagination. Cannot be negative.
	Offset *int `json:"offset,omitempty"`
	// AfterCursor specifies the cursor to paginate after for cursor-based pagination.
	// Cannot be used together with BeforeCursor.
	AfterCursor *string `json:"after_cursor,omitempty"`
	// BeforeCursor specifies the cursor to paginate before for cursor-based pagination.
	// Cannot be used together with AfterCursor.
	BeforeCursor *string `json:"before_cursor,omitempty"`
}

// validate validates the payment list parameters
func (plp *PaymentListParams) validate() error {
	if plp.Limit != nil && *plp.Limit <= 0 {
		return fmt.Errorf("limit must be greater than 0")
	}
	if plp.Limit != nil && *plp.Limit > 100 {
		return fmt.Errorf("limit cannot exceed 100")
	}
	if plp.Offset != nil && *plp.Offset < 0 {
		return fmt.Errorf("offset cannot be negative")
	}
	if plp.AfterCursor != nil && plp.BeforeCursor != nil {
		return fmt.Errorf("cannot specify both after_cursor and before_cursor")
	}
	return nil
}

// PaymentList represents a paginated list of payments returned by the API.
// Contains the payment data along with pagination information for navigating through results.
type PaymentList struct {
	// ID is the list identifier (can be null).
	ID interface{} `json:"id"`
	// Type indicates the resource type, typically "list".
	Type string `json:"type"`
	// Data contains the array of Payment objects for the current page.
	Data []Payment `json:"data"`
	// PageInfo contains pagination metadata for navigating through the result set.
	PageInfo struct {
		// HasPrevious indicates whether there are more payments before the current page.
		HasPrevious bool `json:"has_previous"`
		// HasNext indicates whether there are more payments after the current page.
		HasNext bool `json:"has_next"`
		// StartCursor is the cursor pointing to the first item in the current page.
		StartCursor string `json:"start_cursor"`
		// EndCursor is the cursor pointing to the last item in the current page.
		EndCursor string `json:"end_cursor"`
	} `json:"page_info"`
}

// RefundRequest represents the request to create a refund for a payment.
// Both fields are optional - if Amount is nil, the full payment amount will be refunded.
type RefundRequest struct {
	// Amount is the refund amount in the smallest currency unit (e.g., cents).
	// If nil, the full payment amount will be refunded. Must be positive if specified.
	Amount *int64 `json:"amount,omitempty"`
	// Reason is an optional description of why the refund is being processed.
	// This can be useful for internal tracking and customer communication.
	Reason *string `json:"reason,omitempty"`
}

// validate validates the refund request
func (rr *RefundRequest) validate() error {
	if rr.Amount != nil && *rr.Amount <= 0 {
		return fmt.Errorf("refund amount must be greater than 0")
	}
	return nil
}

// Refund represents a refund object returned by the JustiFi API.
// Contains all the details of a processed or processing refund.
type Refund struct {
	// ID is the unique identifier for the refund.
	ID string `json:"id"`
	// Amount is the refund amount in the smallest currency unit (e.g., cents).
	Amount int64 `json:"amount"`
	// Status indicates the current state of the refund (e.g., "pending", "succeeded", "failed").
	Status string `json:"status"`
	// CreatedAt is the timestamp when the refund was initially created.
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt is the timestamp when the refund was last updated.
	UpdatedAt time.Time `json:"updated_at"`
}

// Create creates a new payment using the provided payment request.
// This method handles payment validation, authentication, and API communication.
//
// Parameters:
//   - ctx: Context for the request, used for timeouts and cancellation
//   - req: The payment request containing payment method token, amount, and currency
//   - subAccountID: The sub-account ID for the payment (can be empty for main account)
//   - idempotencyKey: A unique key to prevent duplicate payments (recommended)
//
// Returns:
//   - *Payment: The created payment object with ID, status, and other details
//   - error: Validation errors, network errors, or API errors
//
// Example:
//
//	payment, err := client.Payment().Create(ctx, &justifi.PaymentRequest{
//	    PaymentMethodToken: "pm_token",
//	    Amount:            2000, // $20.00 in cents
//	    Currency:          "usd",
//	}, "sub_account_id", "unique_key")
func (ps *PaymentService) Create(ctx context.Context, req *PaymentRequest, subAccountID, idempotencyKey string) (*Payment, error) {
	if req == nil {
		return nil, fmt.Errorf("payment request cannot be nil")
	}
	if err := req.validate(); err != nil {
		return nil, fmt.Errorf("validation failed: %w", err)
	}

	var payment Payment
	opts := &internalhttp.RequestOptions{
		SubAccountID:   subAccountID,
		IdempotencyKey: idempotencyKey,
	}

	err := ps.client.httpWrapper.DoRequest(ctx, "POST", "/payments", req, &payment, opts)
	if err != nil {
		return nil, err
	}

	return &payment, nil
}

// Get retrieves a specific payment by its unique identifier.
// Use this method to check payment status, get payment details, or verify payment completion.
//
// Parameters:
//   - ctx: Context for the request, used for timeouts and cancellation
//   - paymentID: The unique identifier of the payment to retrieve
//   - subAccountID: The sub-account ID where the payment was created (can be empty for main account)
//
// Returns:
//   - *Payment: The payment object with current status and details
//   - error: Validation errors if paymentID is empty, network errors, or API errors
//
// Example:
//
//	payment, err := client.Payment().Get(ctx, "payment_id", "sub_account_id")
//	if err != nil {
//	    log.Fatal(err)
//	}
//	fmt.Printf("Payment status: %s\n", payment.Status)
func (ps *PaymentService) Get(ctx context.Context, paymentID, subAccountID string) (*Payment, error) {
	if paymentID == "" {
		return nil, fmt.Errorf("paymentID cannot be empty")
	}

	var payment Payment
	opts := &internalhttp.RequestOptions{
		SubAccountID: subAccountID,
	}

	path := fmt.Sprintf("/payments/%s", paymentID)
	err := ps.client.httpWrapper.DoRequest(ctx, "GET", path, nil, &payment, opts)
	if err != nil {
		return nil, err
	}

	return &payment, nil
}

// List retrieves a paginated list of payments.
// Supports both offset-based and cursor-based pagination for efficient data retrieval.
//
// Parameters:
//   - ctx: Context for the request, used for timeouts and cancellation
//   - params: Optional pagination and filtering parameters (can be nil for defaults)
//   - subAccountID: The sub-account ID to list payments from (can be empty for main account)
//
// Returns:
//   - *PaymentList: A paginated list containing payment data and pagination metadata
//   - error: Validation errors, network errors, or API errors
//
// Example:
//
//	// List first 10 payments
//	params := &justifi.PaymentListParams{
//	    Limit: justifi.Int(10),
//	}
//	payments, err := client.Payment().List(ctx, params, "sub_account_id")
//
//	// Cursor-based pagination
//	nextParams := &justifi.PaymentListParams{
//	    AfterCursor: justifi.String(payments.PageInfo.EndCursor),
//	}
func (ps *PaymentService) List(ctx context.Context, params *PaymentListParams, subAccountID string) (*PaymentList, error) {
	if params != nil {
		if err := params.validate(); err != nil {
			return nil, fmt.Errorf("validation failed: %w", err)
		}
	}

	var paymentList PaymentList
	opts := &internalhttp.RequestOptions{
		SubAccountID: subAccountID,
	}

	// Build query parameters
	path := "/payments"
	if params != nil {
		queryParams := url.Values{}

		if params.Limit != nil {
			queryParams.Set("limit", strconv.Itoa(*params.Limit))
		}
		if params.Offset != nil {
			queryParams.Set("offset", strconv.Itoa(*params.Offset))
		}
		if params.AfterCursor != nil {
			queryParams.Set("after_cursor", *params.AfterCursor)
		}
		if params.BeforeCursor != nil {
			queryParams.Set("before_cursor", *params.BeforeCursor)
		}

		if len(queryParams) > 0 {
			path = fmt.Sprintf("%s?%s", path, queryParams.Encode())
		}
	}

	err := ps.client.httpWrapper.DoRequest(ctx, "GET", path, nil, &paymentList, opts)
	if err != nil {
		return nil, err
	}

	return &paymentList, nil
}

// Refund creates a refund for an existing payment.
// Can process full or partial refunds depending on the RefundRequest parameters.
//
// Parameters:
//   - ctx: Context for the request, used for timeouts and cancellation
//   - paymentID: The unique identifier of the payment to refund
//   - req: The refund request specifying amount and reason (can be nil for full refund)
//   - idempotencyKey: A unique key to prevent duplicate refunds (recommended)
//
// Returns:
//   - *Refund: The created refund object with ID, status, and other details
//   - error: Validation errors, network errors, or API errors
//
// Example:
//
//	// Full refund
//	refund, err := client.Payment().Refund(ctx, "payment_id", nil, "refund_key")
//
//	// Partial refund with reason
//	refund, err := client.Payment().Refund(ctx, "payment_id", &justifi.RefundRequest{
//	    Amount: justifi.Int64(1000), // $10.00 refund
//	    Reason: justifi.String("Customer requested partial refund"),
//	}, "refund_key")
func (ps *PaymentService) Refund(ctx context.Context, paymentID string, req *RefundRequest, idempotencyKey string) (*Refund, error) {
	if paymentID == "" {
		return nil, fmt.Errorf("paymentID cannot be empty")
	}
	if req != nil {
		if err := req.validate(); err != nil {
			return nil, fmt.Errorf("validation failed: %w", err)
		}
	}

	var refund Refund
	opts := &internalhttp.RequestOptions{
		IdempotencyKey: idempotencyKey,
	}

	err := ps.client.httpWrapper.DoRequest(ctx, "POST", "/refunds", req, &refund, opts)
	if err != nil {
		return nil, err
	}

	return &refund, nil
}

// Helper functions for creating pointer values (similar to Stripe's approach).
// These are utility functions that make it easier to work with optional fields
// in API requests without having to manually take addresses of variables.

// String returns a pointer to the provided string value.
// This is useful for setting optional string fields in request structs.
//
// Example:
//
//	params := &PaymentListParams{
//	    AfterCursor: String("cursor_value"),
//	}
func String(v string) *string {
	return &v
}

// Int64 returns a pointer to the provided int64 value.
// This is useful for setting optional int64 fields in request structs.
//
// Example:
//
//	refund := &RefundRequest{
//	    Amount: Int64(1000), // $10.00 in cents
//	}
func Int64(v int64) *int64 {
	return &v
}

// Int returns a pointer to the provided int value.
// This is useful for setting optional int fields in request structs.
//
// Example:
//
//	params := &PaymentListParams{
//	    Limit: Int(25),
//	}
func Int(v int) *int {
	return &v
}
