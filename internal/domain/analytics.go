package domain

import "github.com/shopspring/decimal"

// PeriodType represents an analytics time period.
type PeriodType string

const (
	// PeriodDay represents a calendar day.
	PeriodDay PeriodType = "DAY"

	// PeriodMonth represents a calendar month.
	PeriodMonth PeriodType = "MONTH"

	// PeriodQuarter represents a calendar quarter.
	PeriodQuarter PeriodType = "QUARTER"

	// PeriodYear represents a calendar year.
	PeriodYear PeriodType = "YEAR"
)

// SellerSales represents the total sales amount for a seller.
type SellerSales struct {
	SellerID    int64           `json:"seller_id"`
	SellerName  string          `json:"name"`
	TotalAmount decimal.Decimal `json:"total_amount"`
}

// SellerSalesPage represents a paginated list of seller sales.
type SellerSalesPage struct {
	Items   []SellerSales `json:"items"`
	Page    int           `json:"page"`
	Size    int           `json:"size"`
	Total   int64         `json:"total"`
	HasNext bool          `json:"has_next"`
}

// BestPeriod represents the period with the highest sales amount.
type BestPeriod struct {
	StartDate   string          `json:"start_date"`
	EndDate     string          `json:"end_date"`
	TotalAmount decimal.Decimal `json:"total_amount"`
}
