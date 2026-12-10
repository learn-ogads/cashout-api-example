# GPT Cashouts Example

A small Go example showing how to work with the OGAds GPT site Cashouts API: list cashout requests, fetch one, approve it, and mark it as paid.

## Requirements

- Go 1.27+
- An OGAds Cashout API key

## Setup

Copy the example env file and add your API key:

```sh
cp .env.example .env
```

```
CASHOUT_API_URL="https://members.ogads.com/api/gpt-site"
CASHOUT_API_KEY="your-api-key"
```

## Run

Before running, update the cashout ID in [main.go](main.go). The example uses `response[12].ID`, so replace it with a cashout ID of your choice:

```go
cashoutID := 12345 // your cashout ID
```

> **Note:** Running the example approves that cashout and marks it as paid, so pick one you intend to process.

> **Note:** This example does not actually pay the user through PayPal or any other payment method. It only updates the cashout's status through the API. You need to implement the payout yourself, in the placeholder section of [main.go](main.go) between approving the cashout and marking it as paid.

```sh
go run .
```

## Tests

```sh
go test ./...
```

## Client usage

The `client` package wraps the API:

```go
c := client.NewClient(apiKey)

all, _ := c.GetAll(nil)            // all cashouts (pass a *client.Status to filter)
one, _ := c.GetOne(id)             // a single cashout
_, _ = c.Approve(id)               // mark as approved
_, _ = c.MarkPaid(id)              // mark as paid
_, _ = c.Reject(id, "reason")      // reject with a reason
```

Statuses: `pending`, `approved`, `paid`, `rejected`.
