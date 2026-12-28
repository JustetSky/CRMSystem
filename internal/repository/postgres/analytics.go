package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"crm-system/internal/domain"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"
)

// AnalyticsRepository provides database queries for sales analytics.
type AnalyticsRepository struct {
	pool *pgxpool.Pool
}

// NewAnalyticsRepository creates a new AnalyticsRepository.
func NewAnalyticsRepository(pool *pgxpool.Pool) *AnalyticsRepository {
	return &AnalyticsRepository{pool: pool}
}

// GetTopSeller retrieves the seller with the highest sales amount
// within the specified date range.
func (r *AnalyticsRepository) GetTopSeller(
	ctx context.Context,
	from time.Time,
	to time.Time,
) (*domain.SellerSales, error) {
	query := `
		SELECT
			s.id,
			s.name,
			SUM(t.amount) AS total_amount
		FROM sellers s
		JOIN transactions t ON t.seller_id = s.id
		WHERE t.transaction_date >= $1
		  AND t.transaction_date < $2
		GROUP BY s.id, s.name
		ORDER BY total_amount DESC, s.id ASC
		LIMIT 1
	`

	var result domain.SellerSales

	err := r.pool.QueryRow(ctx, query, from, to).Scan(
		&result.SellerID,
		&result.SellerName,
		&result.TotalAmount,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}

		return nil, fmt.Errorf("get top seller: %w", err)
	}

	return &result, nil
}

// GetSellersBelowAmount retrieves sellers whose total sales amount
// is below the specified threshold within the date range.
func (r *AnalyticsRepository) GetSellersBelowAmount(
	ctx context.Context,
	from time.Time,
	to time.Time,
	amount decimal.Decimal,
	limit int,
	offset int,
) ([]domain.SellerSales, int64, error) {
	countQuery := `
		SELECT COUNT(*)
		FROM (
			SELECT s.id
			FROM sellers s
			LEFT JOIN transactions t
				ON t.seller_id = s.id
				AND t.transaction_date >= $1
				AND t.transaction_date < $2
			GROUP BY s.id
			HAVING COALESCE(SUM(t.amount), 0) < $3
		) AS filtered_sellers
	`

	var total int64

	if err := r.pool.QueryRow(
		ctx,
		countQuery,
		from,
		to,
		amount,
	).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count sellers below amount: %w", err)
	}

	query := `
		SELECT
			s.id,
			s.name,
			COALESCE(SUM(t.amount), 0) AS total_amount
		FROM sellers s
		LEFT JOIN transactions t
			ON t.seller_id = s.id
			AND t.transaction_date >= $1
			AND t.transaction_date < $2
		GROUP BY s.id, s.name
		HAVING COALESCE(SUM(t.amount), 0) < $3
		ORDER BY total_amount ASC, s.id ASC
		LIMIT $4 OFFSET $5
	`

	rows, err := r.pool.Query(
		ctx,
		query,
		from,
		to,
		amount,
		limit,
		offset,
	)
	if err != nil {
		return nil, 0, fmt.Errorf("get sellers below amount: %w", err)
	}
	defer rows.Close()

	results := make([]domain.SellerSales, 0)

	for rows.Next() {
		var seller domain.SellerSales

		if err := rows.Scan(
			&seller.SellerID,
			&seller.SellerName,
			&seller.TotalAmount,
		); err != nil {
			return nil, 0, fmt.Errorf("scan seller sales: %w", err)
		}

		results = append(results, seller)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate seller sales: %w", err)
	}

	return results, total, nil
}

// GetBestPeriod retrieves the period with the highest sales amount
// for a seller within the specified date range.
func (r *AnalyticsRepository) GetBestPeriod(
	ctx context.Context,
	sellerID int64,
	period domain.PeriodType,
	from time.Time,
	to time.Time,
) (*domain.BestPeriod, error) {
	var dateTrunc string

	switch period {
	case domain.PeriodDay:
		dateTrunc = "day"
	case domain.PeriodMonth:
		dateTrunc = "month"
	case domain.PeriodQuarter:
		dateTrunc = "quarter"
	case domain.PeriodYear:
		dateTrunc = "year"
	default:
		return nil, fmt.Errorf("%w: unsupported period", domain.ErrInvalidInput)
	}

	query := `
		SELECT
			DATE_TRUNC($1, transaction_date) AS period_start,
			SUM(amount) AS total_amount
		FROM transactions
		WHERE seller_id = $2
		  AND transaction_date >= $3
		  AND transaction_date < $4
		GROUP BY DATE_TRUNC($1, transaction_date)
		ORDER BY total_amount DESC, period_start ASC
		LIMIT 1
	`

	var result domain.BestPeriod
	var periodStart time.Time

	err := r.pool.QueryRow(
		ctx,
		query,
		dateTrunc,
		sellerID,
		from,
		to,
	).Scan(
		&periodStart,
		&result.TotalAmount,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}

		return nil, fmt.Errorf("get best period: %w", err)
	}

	var periodEnd time.Time

	switch period {
	case domain.PeriodDay:
		periodEnd = periodStart.AddDate(0, 0, 1)
	case domain.PeriodMonth:
		periodEnd = periodStart.AddDate(0, 1, 0)
	case domain.PeriodQuarter:
		periodEnd = periodStart.AddDate(0, 3, 0)
	case domain.PeriodYear:
		periodEnd = periodStart.AddDate(1, 0, 0)
	}

	result.StartDate = periodStart.Format("2006-01-02")
	result.EndDate = periodEnd.AddDate(0, 0, -1).Format("2006-01-02")

	return &result, nil
}
