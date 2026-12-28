package domain

import (
	"time"

	"github.com/shopspring/decimal"
)

// PaymentType represents a transaction payment method.
type PaymentType string

const (
	// PaymentCash represents a cash payment.
	PaymentCash PaymentType = "CASH"

	// PaymentCard represents a card payment.
	PaymentCard PaymentType = "CARD"

	// PaymentTransfer represents a bank transfer payment.
	PaymentTransfer PaymentType = "TRANSFER"
)

// Transaction represents a seller transaction.
type Transaction struct {
	ID              int64           `json:"id"`
	SellerID        int64           `json:"seller_id"`
	Amount          decimal.Decimal `json:"amount"`
	PaymentType     PaymentType     `json:"payment_type"`
	TransactionDate time.Time       `json:"transaction_date"`
}
