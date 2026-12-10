package client

import "time"

type SingleCashoutResponse struct {
	Data Cashout `json:"data"`
}

type CashoutResponse struct {
	Data        []Cashout `json:"data"`
	NextAfterId *int      `json:"next_after_id"`
}

type Cashout struct {
	ID             int          `json:"id"`
	Status         Status       `json:"status"`
	Amount         string       `json:"amount"`
	Currency       string       `json:"currency"`
	PayoutMethod   PayoutMethod `json:"payout_method"`
	PaymentDetails string       `json:"payment_details"`
	PublisherNote  *string      `json:"publisher_note"`
	RequestedAt    time.Time    `json:"requested_at"`
	DecidedAt      *time.Time   `json:"decided_at"`
	PaidAt         *time.Time   `json:"paid_at"`
	EndUser        EndUser      `json:"end_user"`
}

type PayoutMethod struct {
	Name string `json:"name"`
}

type EndUser struct {
	ID    int    `json:"id"`
	Email string `json:"email"`
}
