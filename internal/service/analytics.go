package service

import (
	"context"
	"time"

	"crm-system/internal/domain"

	"github.com/shopspring/decimal"
)

// AnalyticsRepository defines database operations for sales analytics.
type AnalyticsRepository interface {
	GetTopSeller(
		ctx context.Context,
		from time.Time,
		to time.Time,
	) (*domain.SellerSales, error)

	GetSellersBelowAmount(
		ctx context.Context,
		from time.Time,
		to time.Time,
		amount decimal.Decimal,
		limit int,
		offset int,
	) ([]domain.SellerSales, int64, error)

	GetBestPeriod(
		ctx context.Context,
		sellerID int64,
		period domain.PeriodType,
		from time.Time,
		to time.Time,
	) (*domain.BestPeriod, error)
}
