# JustiFi Go SDK

The official Go SDK for the JustiFi payment processing API.

## Installation

```bash
go get github.com/justifi-tech/justifi-go
```

## Configuration

The SDK requires two environment variables:

- `JUSTIFI_CLIENT_ID` - Your JustiFi client ID
- `JUSTIFI_SECRET_TOKEN` - Your JustiFi secret token

## Quick Start

```go
package main

import (
    "context"
    "log"

    justifi "github.com/justifi-tech/justifi-go"
)

func main() {
    // Create client from environment variables
    client, err := justifi.NewFromEnv()
    if err != nil {
        log.Fatal(err)
    }

    ctx := context.Background()

    // Create a payment
    payment, err := client.Payment().Create(ctx, &justifi.PaymentRequest{
        PaymentMethodToken: "pm_your_token",
        Amount:             2000, // $20.00 in cents
        Currency:           "usd",
    }, "your_sub_account_id", "unique-payment-key")

    if err != nil {
        log.Fatal(err)
    }

    log.Printf("Payment created: %s", payment.ID)
}
```

## Client Initialization

### From Environment Variables (Recommended)

```go
client, err := justifi.NewFromEnv()
```

### Direct Credentials

```go
client := justifi.New("your_client_id", "your_secret_token")
```

### Custom HTTP Client

```go
import (
    "net/http"
    "time"
    
    justifi "github.com/justifi-tech/justifi-go"
)

httpClient := &http.Client{
    Timeout: 30 * time.Second,
}

client := justifi.NewWithHTTPClient("your_client_id", "your_secret_token", httpClient)
```

## Payment Operations

### Create Payment

```go
payment, err := client.Payment().Create(ctx, &justifi.PaymentRequest{
    PaymentMethodToken: "pm_token",
    Amount:             2000,
    Currency:           "usd",
}, "sub_account_id", "idempotency_key")
```

### List Payments

```go
payments, err := client.Payment().List(ctx, &justifi.PaymentListParams{
    Limit: justifi.Int(25),
}, "sub_account_id")

for _, payment := range payments.Data {
    fmt.Printf("Payment: %s - %d %s\n", payment.ID, payment.Amount, payment.Currency)
}
```

### Create Refund

```go
refund, err := client.Payment().Refund(ctx, "payment_id", &justifi.RefundRequest{
    Amount: justifi.Int64(1000), // Partial refund
    Reason: justifi.String("customer_request"),
}, "idempotency_key")
```

## Error Handling

The SDK provides detailed error information:

```go
payment, err := client.Payment().Create(ctx, req, subAccount, idempotencyKey)
if err != nil {
    if apiErr, ok := err.(*justifi.APIError); ok {
        switch {
        case apiErr.IsCardDeclined():
            // Handle declined card
        case apiErr.IsInsufficientFunds():
            // Handle insufficient funds
        case apiErr.IsRetryable():
            // Retry the request
        default:
            // Handle other errors
        }
    }
}
```

## Helper Functions

The SDK provides helper functions for creating pointer values:

```go
params := &justifi.PaymentListParams{
    Limit:       justifi.Int(50),
    AfterCursor: justifi.String("cursor_token"),
}

refund := &justifi.RefundRequest{
    Amount: justifi.Int64(1000),
    Reason: justifi.String("customer_request"),
}
```

## API Reference

### PaymentRequest

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| PaymentMethodToken | string | Yes | Token representing the payment method |
| Amount | int64 | Yes | Amount in smallest currency unit (cents) |
| Currency | string | Yes | Three-letter ISO currency code |

### PaymentListParams

| Field | Type | Description |
|-------|------|-------------|
| Limit | *int | Number of payments to return (1-100) |
| Offset | *int | Number of payments to skip |
| AfterCursor | *string | Cursor for pagination |
| BeforeCursor | *string | Cursor for pagination |

### RefundRequest

| Field | Type | Description |
|-------|------|-------------|
| Amount | *int64 | Refund amount in cents (defaults to full payment) |
| Reason | *string | Reason for the refund |

## Testing

### Unit Tests
```bash
make unit
```

### Integration Tests
1. Copy `.env.test.example` to `.env.test`
2. Add your JustiFi test credentials to `.env.test`
3. Run integration tests:
```bash
make integration
```

### All Tests
```bash
make test
```

## Requirements

- Go 1.19 or higher
- Valid JustiFi API credentials

## Support

For support, please contact JustiFi support or visit our documentation.

## License

This SDK is released under the MIT License.