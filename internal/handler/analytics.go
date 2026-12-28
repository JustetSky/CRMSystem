package handler

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"time"

	"crm-system/internal/domain"

	"github.com/shopspring/decimal"
)

type AnalyticsService interface {
	GetMostProductive(
		ctx context.Context,
		period domain.PeriodType,
	) (*domain.SellerSales, error)

	GetSellersWithTotalLessThan(
		ctx context.Context,
		period domain.PeriodType,
		amount decimal.Decimal,
		page int,
		size int,
	) (*domain.SellerSalesPage, error)

	GetBestPeriod(
		ctx context.Context,
		sellerID int64,
		period domain.PeriodType,
		from time.Time,
		to time.Time,
	) (*domain.BestPeriod, error)
}

type AnalyticsHandler struct {
	service AnalyticsService
}

func NewAnalyticsHandler(service AnalyticsService) *AnalyticsHandler {
	return &AnalyticsHandler{
		service: service,
	}
}

// GetMostProductive returns the most productive seller for a period.
// @Summary Get the most productive seller
// @Description Returns the seller with the highest transaction amount for the specified period.
// @Tags Analytics
// @Produce json
// @Param period path string true "Period type" Enums(DAY, MONTH, QUARTER, YEAR)
// @Success 200 {object} domain.SellerSales
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /analytics/most-productive/{period} [get]
func (h *AnalyticsHandler) GetMostProductive(w http.ResponseWriter, r *http.Request) {
	period, ok := parsePeriod(r.PathValue("period"))
	if !ok {
		writeError(
			w,
			http.StatusBadRequest,
			"INVALID_PERIOD",
			"Period must be DAY, MONTH, QUARTER or YEAR",
		)
		return
	}

	result, err := h.service.GetMostProductive(r.Context(), period)
	if err != nil {
		handleError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, result)
}

// GetSellersWithTotalLessThan returns sellers below the specified amount.
// @Summary Get sellers with sales below an amount
// @Description Returns paginated sellers whose total transaction amount is below the specified amount for the selected period.
// @Tags Analytics
// @Produce json
// @Param period query string true "Period type" Enums(DAY, MONTH, QUARTER, YEAR)
// @Param amount query number true "Maximum total transaction amount"
// @Param page query int false "Page number (default: 0)"
// @Param size query int false "Number of items per page (default: 10, maximum: 100)"
// @Success 200 {object} domain.SellerSalesPage
// @Failure 400 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /analytics/sellers/total-less-than [get]
func (h *AnalyticsHandler) GetSellersWithTotalLessThan(
	w http.ResponseWriter,
	r *http.Request,
) {
	period, ok := parsePeriod(r.URL.Query().Get("period"))
	if !ok {
		writeError(
			w,
			http.StatusBadRequest,
			"INVALID_PERIOD",
			"Period must be DAY, MONTH, QUARTER or YEAR",
		)
		return
	}

	amountParam := r.URL.Query().Get("amount")
	if amountParam == "" {
		writeError(
			w,
			http.StatusBadRequest,
			"INVALID_REQUEST",
			"Amount parameter is required",
		)
		return
	}

	amount, err := decimal.NewFromString(amountParam)
	if err != nil {
		writeError(
			w,
			http.StatusBadRequest,
			"INVALID_REQUEST",
			"Amount must be a valid decimal number",
		)
		return
	}

	page, err := parseQueryInt(r, "page", 0)
	if err != nil {
		writeError(
			w,
			http.StatusBadRequest,
			"INVALID_REQUEST",
			"Page must be a non-negative integer",
		)
		return
	}

	size, err := parseQueryInt(r, "size", 10)
	if err != nil || size < 1 || size > 100 {
		writeError(
			w,
			http.StatusBadRequest,
			"INVALID_REQUEST",
			"Size must be between 1 and 100",
		)
		return
	}

	result, err := h.service.GetSellersWithTotalLessThan(
		r.Context(),
		period,
		amount,
		page,
		size,
	)
	if err != nil {
		handleError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, result)
}

// GetBestPeriod returns the best sales period for a seller.
// @Summary Get a seller's best sales period
// @Description Returns the period with the highest total transaction amount for a seller within the specified date range.
// @Tags Analytics
// @Produce json
// @Param sellerId path int true "Seller ID"
// @Param period query string true "Period type" Enums(DAY, MONTH, QUARTER, YEAR)
// @Param from query string true "Start date (YYYY-MM-DD)"
// @Param to query string true "End date (YYYY-MM-DD)"
// @Success 200 {object} domain.BestPeriod
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /analytics/best-period/{sellerId} [get]
func (h *AnalyticsHandler) GetBestPeriod(w http.ResponseWriter, r *http.Request) {
	sellerID, err := strconv.ParseInt(r.PathValue("sellerId"), 10, 64)
	if err != nil || sellerID <= 0 {
		writeError(
			w,
			http.StatusBadRequest,
			"INVALID_ID",
			"Seller ID must be a positive integer",
		)
		return
	}

	period, ok := parsePeriod(r.URL.Query().Get("period"))
	if !ok {
		writeError(
			w,
			http.StatusBadRequest,
			"INVALID_PERIOD",
			"Period must be DAY, MONTH, QUARTER or YEAR",
		)
		return
	}

	from, err := parseDate(r.URL.Query().Get("from"))
	if err != nil {
		writeError(
			w,
			http.StatusBadRequest,
			"INVALID_DATE",
			"from must use YYYY-MM-DD format",
		)
		return
	}

	to, err := parseDate(r.URL.Query().Get("to"))
	if err != nil {
		writeError(
			w,
			http.StatusBadRequest,
			"INVALID_DATE",
			"to must use YYYY-MM-DD format",
		)
		return
	}

	result, err := h.service.GetBestPeriod(
		r.Context(),
		sellerID,
		period,
		from,
		to,
	)
	if err != nil {
		handleError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, result)
}

func parsePeriod(value string) (domain.PeriodType, bool) {
	period := domain.PeriodType(strings.ToUpper(strings.TrimSpace(value)))

	switch period {
	case domain.PeriodDay,
		domain.PeriodMonth,
		domain.PeriodQuarter,
		domain.PeriodYear:
		return period, true
	default:
		return "", false
	}
}

func parseDate(value string) (time.Time, error) {
	if value == "" {
		return time.Time{}, strconv.ErrSyntax
	}

	return time.ParseInLocation("2006-01-02", value, time.Local)
}

func parseQueryInt(r *http.Request, key string, defaultValue int) (int, error) {
	value := r.URL.Query().Get(key)
	if value == "" {
		return defaultValue, nil
	}

	parsed, err := strconv.Atoi(value)
	if err != nil || parsed < 0 {
		return 0, strconv.ErrSyntax
	}

	return parsed, nil
}
