package service

import (
	"context"
	"fmt"
	"time"

	"crm-system/internal/domain"

	"github.com/shopspring/decimal"
)

// AnalyticsService provides business logic for sales analytics.
type AnalyticsService struct {
	repo         AnalyticsRepository
	sellerReader SellerReader
}

// NewAnalyticsService creates a new AnalyticsService.
func NewAnalyticsService(
	repo AnalyticsRepository,
	sellerReader SellerReader,
) *AnalyticsService {
	return &AnalyticsService{
		repo:         repo,
		sellerReader: sellerReader,
	}
}

// GetMostProductive retrieves the most productive seller for the current period.
func (s *AnalyticsService) GetMostProductive(
	ctx context.Context,
	period domain.PeriodType,
) (*domain.SellerSales, error) {
	from, to, err := currentPeriodRange(period, time.Now())
	if err != nil {
		return nil, err
	}

	result, err := s.repo.GetTopSeller(ctx, from, to)
	if err != nil {
		return nil, fmt.Errorf("get most productive seller: %w", err)
	}

	return result, nil
}

// GetSellersWithTotalLessThan retrieves sellers whose sales amount
// is below the specified threshold for the current period.
func (s *AnalyticsService) GetSellersWithTotalLessThan(
	ctx context.Context,
	period domain.PeriodType,
	amount decimal.Decimal,
	page int,
	size int,
) (*domain.SellerSalesPage, error) {
	if amount.IsNegative() {
		return nil, fmt.Errorf(
			"%w: amount must not be negative",
			domain.ErrInvalidInput,
		)
	}

	if page < 0 || size <= 0 || size > 100 {
		return nil, fmt.Errorf(
			"%w: page must be non-negative and size must be between 1 and 100",
			domain.ErrInvalidInput,
		)
	}

	from, to, err := currentPeriodRange(period, time.Now())
	if err != nil {
		return nil, err
	}

	offset := page * size

	items, total, err := s.repo.GetSellersBelowAmount(
		ctx,
		from,
		to,
		amount,
		size,
		offset,
	)
	if err != nil {
		return nil, fmt.Errorf("get sellers with total below amount: %w", err)
	}

	return &domain.SellerSalesPage{
		Items:   items,
		Page:    page,
		Size:    size,
		Total:   total,
		HasNext: int64(offset+len(items)) < total,
	}, nil
}

// GetBestPeriod retrieves the best sales period for a seller
// within the specified date range.
func (s *AnalyticsService) GetBestPeriod(
	ctx context.Context,
	sellerID int64,
	period domain.PeriodType,
	from time.Time,
	to time.Time,
) (*domain.BestPeriod, error) {
	if sellerID <= 0 {
		return nil, fmt.Errorf(
			"%w: seller ID must be positive",
			domain.ErrInvalidInput,
		)
	}

	if err := validatePeriod(period); err != nil {
		return nil, err
	}

	if from.After(to) {
		return nil, fmt.Errorf(
			"%w: from must not be after to",
			domain.ErrInvalidInput,
		)
	}

	if _, err := s.sellerReader.GetByID(ctx, sellerID); err != nil {
		return nil, fmt.Errorf("find seller: %w", err)
	}

	// The API accepts inclusive calendar dates.
	// Add one day to make the upper boundary exclusive.
	toExclusive := to.AddDate(0, 0, 1)

	result, err := s.repo.GetBestPeriod(
		ctx,
		sellerID,
		period,
		from,
		toExclusive,
	)
	if err != nil {
		return nil, fmt.Errorf("get best period: %w", err)
	}

	return result, nil
}

func currentPeriodRange(
	period domain.PeriodType,
	now time.Time,
) (time.Time, time.Time, error) {
	if err := validatePeriod(period); err != nil {
		return time.Time{}, time.Time{}, err
	}

	year, month, day := now.Date()
	var start time.Time

	switch period {
	case domain.PeriodDay:
		start = time.Date(
			year,
			month,
			day,
			0, 0, 0, 0,
			now.Location(),
		)

	case domain.PeriodMonth:
		start = time.Date(
			year,
			month,
			1,
			0, 0, 0, 0,
			now.Location(),
		)

	case domain.PeriodQuarter:
		startMonth := time.Month(((int(month)-1)/3)*3 + 1)

		start = time.Date(
			year,
			startMonth,
			1,
			0, 0, 0, 0,
			now.Location(),
		)

	case domain.PeriodYear:
		start = time.Date(
			year,
			time.January,
			1,
			0, 0, 0, 0,
			now.Location(),
		)
	}

	return start, now, nil
}

func validatePeriod(period domain.PeriodType) error {
	switch period {
	case domain.PeriodDay,
		domain.PeriodMonth,
		domain.PeriodQuarter,
		domain.PeriodYear:
		return nil

	default:
		return fmt.Errorf(
			"%w: unsupported period",
			domain.ErrInvalidInput,
		)
	}
}
