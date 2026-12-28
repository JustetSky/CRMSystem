package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"crm-system/internal/domain"

	"github.com/shopspring/decimal"
)

type analyticsRepositoryMock struct {
	topSeller    *domain.SellerSales
	topSellerErr error

	sellers    []domain.SellerSales
	total      int64
	sellersErr error

	bestPeriod    *domain.BestPeriod
	bestPeriodErr error

	topSellerCalls  int
	sellersCalls    int
	bestPeriodCalls int

	from     time.Time
	to       time.Time
	sellerID int64
	period   domain.PeriodType
	amount   decimal.Decimal
	limit    int
	offset   int
}

func (m *analyticsRepositoryMock) GetTopSeller(
	_ context.Context,
	from time.Time,
	to time.Time,
) (*domain.SellerSales, error) {
	m.topSellerCalls++
	m.from = from
	m.to = to

	return m.topSeller, m.topSellerErr
}

func (m *analyticsRepositoryMock) GetSellersBelowAmount(
	_ context.Context,
	from time.Time,
	to time.Time,
	amount decimal.Decimal,
	limit int,
	offset int,
) ([]domain.SellerSales, int64, error) {
	m.sellersCalls++
	m.from = from
	m.to = to
	m.amount = amount
	m.limit = limit
	m.offset = offset

	return m.sellers, m.total, m.sellersErr
}

func (m *analyticsRepositoryMock) GetBestPeriod(
	_ context.Context,
	sellerID int64,
	period domain.PeriodType,
	from time.Time,
	to time.Time,
) (*domain.BestPeriod, error) {
	m.bestPeriodCalls++
	m.sellerID = sellerID
	m.period = period
	m.from = from
	m.to = to

	return m.bestPeriod, m.bestPeriodErr
}

func TestAnalyticsService_GetMostProductive(t *testing.T) {
	repositoryErr := errors.New("repository failure")
	expected := &domain.SellerSales{
		SellerID:    1,
		SellerName:  "John Johnson",
		TotalAmount: decimal.NewFromInt(1000),
	}

	tests := []struct {
		name       string
		period     domain.PeriodType
		repoResult *domain.SellerSales
		repoErr    error
		wantErr    error
	}{
		{
			name:       "success",
			period:     domain.PeriodMonth,
			repoResult: expected,
		},
		{
			name:    "invalid period",
			period:  "INVALID",
			wantErr: domain.ErrInvalidInput,
		},
		{
			name:    "repository error",
			period:  domain.PeriodYear,
			repoErr: repositoryErr,
			wantErr: repositoryErr,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &analyticsRepositoryMock{
				topSeller:    tt.repoResult,
				topSellerErr: tt.repoErr,
			}
			service := NewAnalyticsService(repo, &sellerReaderMock{})

			result, err := service.GetMostProductive(
				context.Background(),
				tt.period,
			)

			if tt.wantErr != nil && !errors.Is(err, tt.wantErr) {
				t.Fatalf("expected error %v, got %v", tt.wantErr, err)
			}
			if tt.wantErr == nil && err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
			if tt.name == "success" && result != expected {
				t.Errorf("expected result %+v, got %+v", expected, result)
			}
			if tt.period == domain.PeriodMonth && repo.topSellerCalls != 1 {
				t.Errorf("expected 1 repository call, got %d", repo.topSellerCalls)
			}
			if tt.period == "INVALID" && repo.topSellerCalls != 0 {
				t.Errorf("repository should not be called for invalid period")
			}
		})
	}
}

func TestAnalyticsService_GetSellersWithTotalLessThan(t *testing.T) {
	repositoryErr := errors.New("repository failure")
	expectedItems := []domain.SellerSales{
		{
			SellerID:    1,
			SellerName:  "John Johnson",
			TotalAmount: decimal.NewFromInt(500),
		},
	}

	tests := []struct {
		name        string
		period      domain.PeriodType
		amount      decimal.Decimal
		page        int
		size        int
		items       []domain.SellerSales
		total       int64
		repoErr     error
		wantErr     error
		wantCalls   int
		wantHasNext bool
		wantOffset  int
	}{
		{
			name:        "success with next page",
			period:      domain.PeriodMonth,
			amount:      decimal.NewFromInt(1000),
			page:        0,
			size:        1,
			items:       expectedItems,
			total:       2,
			wantCalls:   1,
			wantHasNext: true,
		},
		{
			name:       "last page",
			period:     domain.PeriodMonth,
			amount:     decimal.NewFromInt(1000),
			page:       1,
			size:       1,
			items:      expectedItems,
			total:      2,
			wantCalls:  1,
			wantOffset: 1,
		},
		{
			name:    "negative amount",
			period:  domain.PeriodMonth,
			amount:  decimal.NewFromInt(-1),
			size:    10,
			wantErr: domain.ErrInvalidInput,
		},
		{
			name:    "negative page",
			period:  domain.PeriodMonth,
			amount:  decimal.Zero,
			page:    -1,
			size:    10,
			wantErr: domain.ErrInvalidInput,
		},
		{
			name:    "zero size",
			period:  domain.PeriodMonth,
			amount:  decimal.Zero,
			size:    0,
			wantErr: domain.ErrInvalidInput,
		},
		{
			name:    "size exceeds maximum",
			period:  domain.PeriodMonth,
			amount:  decimal.Zero,
			size:    101,
			wantErr: domain.ErrInvalidInput,
		},
		{
			name:    "invalid period",
			period:  "INVALID",
			amount:  decimal.Zero,
			size:    10,
			wantErr: domain.ErrInvalidInput,
		},
		{
			name:      "repository error",
			period:    domain.PeriodYear,
			amount:    decimal.Zero,
			size:      10,
			repoErr:   repositoryErr,
			wantErr:   repositoryErr,
			wantCalls: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &analyticsRepositoryMock{
				sellers:    tt.items,
				total:      tt.total,
				sellersErr: tt.repoErr,
			}
			service := NewAnalyticsService(repo, &sellerReaderMock{})

			result, err := service.GetSellersWithTotalLessThan(
				context.Background(),
				tt.period,
				tt.amount,
				tt.page,
				tt.size,
			)

			if tt.wantErr != nil && !errors.Is(err, tt.wantErr) {
				t.Fatalf("expected error %v, got %v", tt.wantErr, err)
			}
			if tt.wantErr == nil && err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
			if tt.wantErr != nil {
				return
			}

			if result.Page != tt.page {
				t.Errorf("expected page %d, got %d", tt.page, result.Page)
			}
			if result.Size != tt.size {
				t.Errorf("expected size %d, got %d", tt.size, result.Size)
			}
			if result.Total != tt.total {
				t.Errorf("expected total %d, got %d", tt.total, result.Total)
			}
			if result.HasNext != tt.wantHasNext {
				t.Errorf("expected has_next %v, got %v", tt.wantHasNext, result.HasNext)
			}
			if repo.offset != tt.wantOffset {
				t.Errorf("expected offset %d, got %d", tt.wantOffset, repo.offset)
			}
			if repo.limit != tt.size {
				t.Errorf("expected limit %d, got %d", tt.size, repo.limit)
			}
			if repo.sellersCalls != tt.wantCalls {
				t.Errorf("expected %d repository calls, got %d", tt.wantCalls, repo.sellersCalls)
			}
		})
	}
}

func TestAnalyticsService_GetBestPeriod(t *testing.T) {
	repositoryErr := errors.New("repository failure")
	sellerErr := errors.New("seller not found")

	from := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, time.January, 31, 0, 0, 0, 0, time.UTC)

	expected := &domain.BestPeriod{
		StartDate:   "2026-01-01",
		EndDate:     "2026-01-31",
		TotalAmount: decimal.NewFromInt(5000),
	}

	tests := []struct {
		name            string
		sellerID        int64
		period          domain.PeriodType
		from            time.Time
		to              time.Time
		sellerErr       error
		repoErr         error
		wantErr         error
		wantSellerCalls int
		wantRepoCalls   int
	}{
		{
			name:            "success",
			sellerID:        1,
			period:          domain.PeriodMonth,
			from:            from,
			to:              to,
			wantSellerCalls: 1,
			wantRepoCalls:   1,
		},
		{
			name:     "invalid seller ID",
			sellerID: 0,
			period:   domain.PeriodMonth,
			from:     from,
			to:       to,
			wantErr:  domain.ErrInvalidInput,
		},
		{
			name:     "invalid period",
			sellerID: 1,
			period:   "INVALID",
			from:     from,
			to:       to,
			wantErr:  domain.ErrInvalidInput,
		},
		{
			name:     "from after to",
			sellerID: 1,
			period:   domain.PeriodMonth,
			from:     to,
			to:       from,
			wantErr:  domain.ErrInvalidInput,
		},
		{
			name:            "seller not found",
			sellerID:        1,
			period:          domain.PeriodMonth,
			from:            from,
			to:              to,
			sellerErr:       sellerErr,
			wantErr:         sellerErr,
			wantSellerCalls: 1,
		},
		{
			name:            "repository error",
			sellerID:        1,
			period:          domain.PeriodMonth,
			from:            from,
			to:              to,
			repoErr:         repositoryErr,
			wantErr:         repositoryErr,
			wantSellerCalls: 1,
			wantRepoCalls:   1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &analyticsRepositoryMock{
				bestPeriod:    expected,
				bestPeriodErr: tt.repoErr,
			}
			sellerReader := &sellerReaderMock{
				seller: &domain.Seller{ID: 1},
				err:    tt.sellerErr,
			}
			service := NewAnalyticsService(repo, sellerReader)

			result, err := service.GetBestPeriod(
				context.Background(),
				tt.sellerID,
				tt.period,
				tt.from,
				tt.to,
			)

			if tt.wantErr != nil && !errors.Is(err, tt.wantErr) {
				t.Fatalf("expected error %v, got %v", tt.wantErr, err)
			}
			if tt.wantErr == nil && err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
			if tt.wantErr == nil && result != expected {
				t.Errorf("expected result %+v, got %+v", expected, result)
			}

			if sellerReader.calls != tt.wantSellerCalls {
				t.Errorf(
					"expected %d seller reader calls, got %d",
					tt.wantSellerCalls,
					sellerReader.calls,
				)
			}
			if repo.bestPeriodCalls != tt.wantRepoCalls {
				t.Errorf(
					"expected %d repository calls, got %d",
					tt.wantRepoCalls,
					repo.bestPeriodCalls,
				)
			}

			if tt.wantRepoCalls > 0 {
				expectedTo := tt.to.AddDate(0, 0, 1)
				if !repo.to.Equal(expectedTo) {
					t.Errorf(
						"expected exclusive upper boundary %v, got %v",
						expectedTo,
						repo.to,
					)
				}
			}
		})
	}
}

func TestCurrentPeriodRange(t *testing.T) {
	location := time.UTC
	now := time.Date(2026, time.May, 17, 14, 30, 0, 0, location)

	tests := []struct {
		name      string
		period    domain.PeriodType
		wantStart time.Time
		wantErr   error
	}{
		{
			name:      "day",
			period:    domain.PeriodDay,
			wantStart: time.Date(2026, time.May, 17, 0, 0, 0, 0, location),
		},
		{
			name:      "month",
			period:    domain.PeriodMonth,
			wantStart: time.Date(2026, time.May, 1, 0, 0, 0, 0, location),
		},
		{
			name:      "quarter",
			period:    domain.PeriodQuarter,
			wantStart: time.Date(2026, time.April, 1, 0, 0, 0, 0, location),
		},
		{
			name:      "year",
			period:    domain.PeriodYear,
			wantStart: time.Date(2026, time.January, 1, 0, 0, 0, 0, location),
		},
		{
			name:    "invalid period",
			period:  "INVALID",
			wantErr: domain.ErrInvalidInput,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			start, end, err := currentPeriodRange(tt.period, now)

			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("expected error %v, got %v", tt.wantErr, err)
				}
				return
			}

			if err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
			if !start.Equal(tt.wantStart) {
				t.Errorf("expected start %v, got %v", tt.wantStart, start)
			}
			if !end.Equal(now) {
				t.Errorf("expected end %v, got %v", now, end)
			}
		})
	}
}

func TestValidatePeriod(t *testing.T) {
	tests := []struct {
		name    string
		period  domain.PeriodType
		wantErr error
	}{
		{name: "day", period: domain.PeriodDay},
		{name: "month", period: domain.PeriodMonth},
		{name: "quarter", period: domain.PeriodQuarter},
		{name: "year", period: domain.PeriodYear},
		{name: "invalid", period: "INVALID", wantErr: domain.ErrInvalidInput},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validatePeriod(tt.period)

			if tt.wantErr != nil && !errors.Is(err, tt.wantErr) {
				t.Fatalf("expected error %v, got %v", tt.wantErr, err)
			}
			if tt.wantErr == nil && err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
		})
	}
}
