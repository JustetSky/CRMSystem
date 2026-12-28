package domain

import (
	"github.com/shopspring/decimal"
)

type PeriodType string

const (
	PeriodDay     PeriodType = "DAY"
	PeriodMonth   PeriodType = "MONTH"
	PeriodQuarter PeriodType = "QUARTER"
	PeriodYear    PeriodType = "YEAR"
)

type SellerSales struct {
	SellerID    int64           `json:"seller_id"`
	SellerName  string          `json:"name"`
	TotalAmount decimal.Decimal `json:"total_amount"`
}

type SellerSalesPage struct {
	Items   []SellerSales `json:"items"`
	Page    int           `json:"page"`
	Size    int           `json:"size"`
	Total   int64         `json:"total"`
	HasNext bool          `json:"has_next"`
}

type BestPeriod struct {
	StartDate   string          `json:"start_date"`
	EndDate     string          `json:"end_date"`
	TotalAmount decimal.Decimal `json:"total_amount"`
}
