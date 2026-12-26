package domain

import (
	"time"

	"github.com/shopspring/decimal"
)

type PaymentType string

const (
	PaymentCash     PaymentType = "CASH"
	PaymentCard     PaymentType = "CARD"
	PaymentTransfer PaymentType = "TRANSFER"
)

type Transaction struct {
	ID              int64           `json:"id"`
	SellerID        int64           `json:"seller_id"`
	Amount          decimal.Decimal `json:"amount"`
	PaymentType     PaymentType     `json:"payment_type"`
	TransactionDate time.Time       `json:"transaction_date"`
}
