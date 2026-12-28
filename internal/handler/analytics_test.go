package handler

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"crm-system/internal/domain"

	"github.com/shopspring/decimal"
)

type analyticsServiceMock struct {
	getMostProductiveFunc func(context.Context, domain.PeriodType) (*domain.SellerSales, error)
	getSellersFunc        func(context.Context, domain.PeriodType, decimal.Decimal, int, int) (*domain.SellerSalesPage, error)
	getBestPeriodFunc     func(context.Context, int64, domain.PeriodType, time.Time, time.Time) (*domain.BestPeriod, error)
}

func (m *analyticsServiceMock) GetMostProductive(
	ctx context.Context,
	period domain.PeriodType,
) (*domain.SellerSales, error) {
	return m.getMostProductiveFunc(ctx, period)
}

func (m *analyticsServiceMock) GetSellersWithTotalLessThan(
	ctx context.Context,
	period domain.PeriodType,
	amount decimal.Decimal,
	page int,
	size int,
) (*domain.SellerSalesPage, error) {
	return m.getSellersFunc(ctx, period, amount, page, size)
}

func (m *analyticsServiceMock) GetBestPeriod(
	ctx context.Context,
	sellerID int64,
	period domain.PeriodType,
	from time.Time,
	to time.Time,
) (*domain.BestPeriod, error) {
	return m.getBestPeriodFunc(ctx, sellerID, period, from, to)
}

func TestAnalyticsHandler_GetMostProductive(t *testing.T) {
	tests := []struct {
		name       string
		period     string
		serviceErr error
		wantStatus int
	}{
		{name: "day", period: "DAY", wantStatus: http.StatusOK},
		{name: "month", period: "MONTH", wantStatus: http.StatusOK},
		{name: "quarter", period: "QUARTER", wantStatus: http.StatusOK},
		{name: "year", period: "YEAR", wantStatus: http.StatusOK},
		{name: "lowercase period", period: "month", wantStatus: http.StatusOK},
		{name: "invalid period", period: "WEEK", wantStatus: http.StatusBadRequest},
		{name: "empty period", period: "", wantStatus: http.StatusBadRequest},
		{name: "not found", period: "DAY", serviceErr: domain.ErrNotFound, wantStatus: http.StatusNotFound},
		{name: "internal error", period: "DAY", serviceErr: errors.New("repository failure"), wantStatus: http.StatusInternalServerError},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := &analyticsServiceMock{
				getMostProductiveFunc: func(_ context.Context, period domain.PeriodType) (*domain.SellerSales, error) {
					if tt.wantStatus == http.StatusOK || tt.serviceErr != nil {
						if period == "" {
							t.Error("expected a valid period")
						}
					}

					return &domain.SellerSales{}, tt.serviceErr
				},
			}

			handler := NewAnalyticsHandler(service)
			request := httptest.NewRequest(http.MethodGet, "/api/v1/analytics/most-productive/"+tt.period, nil)
			request.SetPathValue("period", tt.period)
			response := httptest.NewRecorder()

			handler.GetMostProductive(response, request)

			if response.Code != tt.wantStatus {
				t.Fatalf("expected status %d, got %d", tt.wantStatus, response.Code)
			}
		})
	}
}

func TestAnalyticsHandler_GetSellersWithTotalLessThan(t *testing.T) {
	tests := []struct {
		name       string
		query      string
		serviceErr error
		wantStatus int
	}{
		{name: "success with defaults", query: "period=MONTH&amount=100", wantStatus: http.StatusOK},
		{name: "success with pagination", query: "period=DAY&amount=100.50&page=2&size=20", wantStatus: http.StatusOK},
		{name: "invalid period", query: "period=WEEK&amount=100", wantStatus: http.StatusBadRequest},
		{name: "missing amount", query: "period=DAY", wantStatus: http.StatusBadRequest},
		{name: "invalid amount", query: "period=DAY&amount=abc", wantStatus: http.StatusBadRequest},
		{name: "invalid page", query: "period=DAY&amount=100&page=-1", wantStatus: http.StatusBadRequest},
		{name: "non-numeric page", query: "period=DAY&amount=100&page=abc", wantStatus: http.StatusBadRequest},
		{name: "invalid size zero", query: "period=DAY&amount=100&size=0", wantStatus: http.StatusBadRequest},
		{name: "invalid size too large", query: "period=DAY&amount=100&size=101", wantStatus: http.StatusBadRequest},
		{name: "non-numeric size", query: "period=DAY&amount=100&size=abc", wantStatus: http.StatusBadRequest},
		{name: "service error", query: "period=DAY&amount=100", serviceErr: errors.New("repository failure"), wantStatus: http.StatusInternalServerError},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := &analyticsServiceMock{
				getSellersFunc: func(
					_ context.Context,
					_ domain.PeriodType,
					_ decimal.Decimal,
					_ int,
					_ int,
				) (*domain.SellerSalesPage, error) {
					return &domain.SellerSalesPage{}, tt.serviceErr
				},
			}

			handler := NewAnalyticsHandler(service)
			request := httptest.NewRequest(
				http.MethodGet,
				"/api/v1/analytics/sellers/total-less-than?"+tt.query,
				nil,
			)
			response := httptest.NewRecorder()

			handler.GetSellersWithTotalLessThan(response, request)

			if response.Code != tt.wantStatus {
				t.Fatalf("expected status %d, got %d", tt.wantStatus, response.Code)
			}
		})
	}
}

func TestAnalyticsHandler_GetBestPeriod(t *testing.T) {
	tests := []struct {
		name       string
		sellerID   string
		query      string
		serviceErr error
		wantStatus int
	}{
		{
			name:       "success",
			sellerID:   "1",
			query:      "period=MONTH&from=2026-01-01&to=2026-12-31",
			wantStatus: http.StatusOK,
		},
		{
			name:       "invalid seller ID",
			sellerID:   "abc",
			query:      "period=MONTH&from=2026-01-01&to=2026-12-31",
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "zero seller ID",
			sellerID:   "0",
			query:      "period=MONTH&from=2026-01-01&to=2026-12-31",
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "invalid period",
			sellerID:   "1",
			query:      "period=WEEK&from=2026-01-01&to=2026-12-31",
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "invalid from date",
			sellerID:   "1",
			query:      "period=MONTH&from=01-01-2026&to=2026-12-31",
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "missing from date",
			sellerID:   "1",
			query:      "period=MONTH&to=2026-12-31",
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "invalid to date",
			sellerID:   "1",
			query:      "period=MONTH&from=2026-01-01&to=31-12-2026",
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "missing to date",
			sellerID:   "1",
			query:      "period=MONTH&from=2026-01-01",
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "not found",
			sellerID:   "1",
			query:      "period=MONTH&from=2026-01-01&to=2026-12-31",
			serviceErr: domain.ErrNotFound,
			wantStatus: http.StatusNotFound,
		},
		{
			name:       "internal error",
			sellerID:   "1",
			query:      "period=MONTH&from=2026-01-01&to=2026-12-31",
			serviceErr: errors.New("repository failure"),
			wantStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := &analyticsServiceMock{
				getBestPeriodFunc: func(
					_ context.Context,
					sellerID int64,
					_ domain.PeriodType,
					from time.Time,
					to time.Time,
				) (*domain.BestPeriod, error) {
					if sellerID != 1 {
						t.Errorf("expected seller ID 1, got %d", sellerID)
					}

					if from.IsZero() || to.IsZero() {
						t.Error("expected parsed dates")
					}

					return &domain.BestPeriod{}, tt.serviceErr
				},
			}

			handler := NewAnalyticsHandler(service)
			request := httptest.NewRequest(
				http.MethodGet,
				"/api/v1/analytics/best-period/"+tt.sellerID+"?"+tt.query,
				nil,
			)
			request.SetPathValue("sellerId", tt.sellerID)
			response := httptest.NewRecorder()

			handler.GetBestPeriod(response, request)

			if response.Code != tt.wantStatus {
				t.Fatalf("expected status %d, got %d", tt.wantStatus, response.Code)
			}
		})
	}
}

func TestParsePeriod(t *testing.T) {
	tests := []struct {
		name   string
		value  string
		want   domain.PeriodType
		wantOK bool
	}{
		{name: "day", value: "DAY", want: domain.PeriodDay, wantOK: true},
		{name: "month", value: "MONTH", want: domain.PeriodMonth, wantOK: true},
		{name: "quarter", value: "QUARTER", want: domain.PeriodQuarter, wantOK: true},
		{name: "year", value: "YEAR", want: domain.PeriodYear, wantOK: true},
		{name: "lowercase", value: "month", want: domain.PeriodMonth, wantOK: true},
		{name: "with spaces", value: " day ", want: domain.PeriodDay, wantOK: true},
		{name: "invalid", value: "WEEK", wantOK: false},
		{name: "empty", value: "", wantOK: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := parsePeriod(tt.value)

			if got != tt.want {
				t.Errorf("expected period %q, got %q", tt.want, got)
			}

			if ok != tt.wantOK {
				t.Errorf("expected ok %v, got %v", tt.wantOK, ok)
			}
		})
	}
}

func TestParseDate(t *testing.T) {
	tests := []struct {
		name    string
		value   string
		wantErr bool
	}{
		{name: "valid date", value: "2026-12-28"},
		{name: "invalid format", value: "28-12-2026", wantErr: true},
		{name: "invalid date", value: "2026-13-40", wantErr: true},
		{name: "empty date", value: "", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseDate(tt.value)

			if (err != nil) != tt.wantErr {
				t.Fatalf("expected error %v, got %v", tt.wantErr, err)
			}

			if !tt.wantErr && got.Format("2006-01-02") != tt.value {
				t.Errorf("expected date %s, got %s", tt.value, got.Format("2006-01-02"))
			}
		})
	}
}

func TestParseQueryInt(t *testing.T) {
	tests := []struct {
		name         string
		query        string
		key          string
		defaultValue int
		want         int
		wantErr      bool
	}{
		{name: "valid value", query: "page=5", key: "page", want: 5},
		{name: "default value", query: "", key: "page", defaultValue: 10, want: 10},
		{name: "zero value", query: "page=0", key: "page", want: 0},
		{name: "negative value", query: "page=-1", key: "page", wantErr: true},
		{name: "invalid value", query: "page=abc", key: "page", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			request := httptest.NewRequest(
				http.MethodGet,
				"/?"+tt.query,
				nil,
			)

			got, err := parseQueryInt(request, tt.key, tt.defaultValue)

			if (err != nil) != tt.wantErr {
				t.Fatalf("expected error %v, got %v", tt.wantErr, err)
			}

			if !tt.wantErr && got != tt.want {
				t.Errorf("expected %d, got %d", tt.want, got)
			}
		})
	}
}

func TestAnalyticsHandler_GetSellersWithTotalLessThan_PassesParameters(t *testing.T) {
	expectedAmount := decimal.RequireFromString("125.50")
	called := false

	service := &analyticsServiceMock{
		getSellersFunc: func(
			_ context.Context,
			period domain.PeriodType,
			amount decimal.Decimal,
			page int,
			size int,
		) (*domain.SellerSalesPage, error) {
			called = true

			if period != domain.PeriodMonth {
				t.Errorf("expected period MONTH, got %s", period)
			}

			if !amount.Equal(expectedAmount) {
				t.Errorf("expected amount %s, got %s", expectedAmount, amount)
			}

			if page != 2 || size != 20 {
				t.Errorf("expected page 2 and size 20, got page %d and size %d", page, size)
			}

			return &domain.SellerSalesPage{}, nil
		},
	}

	handler := NewAnalyticsHandler(service)
	request := httptest.NewRequest(
		http.MethodGet,
		"/api/v1/analytics/sellers/total-less-than?"+url.Values{
			"period": {"MONTH"},
			"amount": {"125.50"},
			"page":   {"2"},
			"size":   {"20"},
		}.Encode(),
		nil,
	)
	response := httptest.NewRecorder()

	handler.GetSellersWithTotalLessThan(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, response.Code)
	}

	if !called {
		t.Error("expected service to be called")
	}
}
