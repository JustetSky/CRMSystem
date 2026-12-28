package postgres

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"

	"crm-system/internal/domain"
)

func TestAnalyticsRepository_GetTopSeller(t *testing.T) {
	pool := newTestPool(t)
	cleanTestDatabase(t, pool)

	repo := NewAnalyticsRepository(pool)
	sellerRepo := NewSellerRepository(pool)
	transactionRepo := NewTransactionRepository(pool)
	ctx := context.Background()

	first := createTestSeller(t, pool)
	second := createTestSeller(t, pool)

	createAnalyticsTestTransaction(
		t, pool, transactionRepo, first.ID, "100.00", "2026-01-10", domain.PaymentCash,
	)
	createAnalyticsTestTransaction(
		t, pool, transactionRepo, second.ID, "300.00", "2026-01-15", domain.PaymentCard,
	)
	createAnalyticsTestTransaction(
		t, pool, transactionRepo, first.ID, "250.00", "2026-01-20", domain.PaymentTransfer,
	)

	_ = sellerRepo

	from := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)

	got, err := repo.GetTopSeller(ctx, from, to)
	if err != nil {
		t.Fatalf("GetTopSeller() error = %v", err)
	}

	if got.SellerID != first.ID {
		t.Errorf("SellerID = %d, want %d", got.SellerID, first.ID)
	}

	if !got.TotalAmount.Equal(decimal.RequireFromString("350.00")) {
		t.Errorf("TotalAmount = %s, want 350.00", got.TotalAmount)
	}
}

func TestAnalyticsRepository_GetTopSeller_NotFound(t *testing.T) {
	pool := newTestPool(t)
	cleanTestDatabase(t, pool)

	repo := NewAnalyticsRepository(pool)

	from := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)

	_, err := repo.GetTopSeller(context.Background(), from, to)

	if !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestAnalyticsRepository_GetSellersBelowAmount(t *testing.T) {
	pool := newTestPool(t)
	cleanTestDatabase(t, pool)

	repo := NewAnalyticsRepository(pool)
	transactionRepo := NewTransactionRepository(pool)
	ctx := context.Background()

	first := createTestSeller(t, pool)
	second := createTestSeller(t, pool)
	third := createTestSeller(t, pool)

	createAnalyticsTestTransaction(
		t, pool, transactionRepo, first.ID, "100.00", "2026-01-10", domain.PaymentCash,
	)
	createAnalyticsTestTransaction(
		t, pool, transactionRepo, second.ID, "200.00", "2026-01-15", domain.PaymentCard,
	)

	from := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)
	amount := decimal.RequireFromString("250.00")

	got, total, err := repo.GetSellersBelowAmount(
		ctx,
		from,
		to,
		amount,
		10,
		0,
	)
	if err != nil {
		t.Fatalf("GetSellersBelowAmount() error = %v", err)
	}

	if total != 3 {
		t.Errorf("total = %d, want 3", total)
	}

	if len(got) != 3 {
		t.Fatalf("expected 3 sellers, got %d", len(got))
	}

	if got[0].SellerID != third.ID {
		t.Errorf("first seller ID = %d, want %d", got[0].SellerID, third.ID)
	}

	if !got[0].TotalAmount.Equal(decimal.Zero) {
		t.Errorf("first seller amount = %s, want 0", got[0].TotalAmount)
	}

	if got[1].SellerID != first.ID {
		t.Errorf("second seller ID = %d, want %d", got[1].SellerID, first.ID)
	}

	if got[2].SellerID != second.ID {
		t.Errorf("third seller ID = %d, want %d", got[2].SellerID, second.ID)
	}
}

func TestAnalyticsRepository_GetSellersBelowAmount_Pagination(t *testing.T) {
	pool := newTestPool(t)
	cleanTestDatabase(t, pool)

	repo := NewAnalyticsRepository(pool)
	transactionRepo := NewTransactionRepository(pool)
	ctx := context.Background()

	first := createTestSeller(t, pool)
	second := createTestSeller(t, pool)
	third := createTestSeller(t, pool)

	createAnalyticsTestTransaction(
		t, pool, transactionRepo, first.ID, "100.00", "2026-01-10", domain.PaymentCash,
	)
	createAnalyticsTestTransaction(
		t, pool, transactionRepo, second.ID, "200.00", "2026-01-15", domain.PaymentCard,
	)
	createAnalyticsTestTransaction(
		t, pool, transactionRepo, third.ID, "300.00", "2026-01-20", domain.PaymentTransfer,
	)

	from := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)
	amount := decimal.RequireFromString("500.00")

	got, total, err := repo.GetSellersBelowAmount(
		ctx,
		from,
		to,
		amount,
		2,
		1,
	)
	if err != nil {
		t.Fatalf("GetSellersBelowAmount() error = %v", err)
	}

	if total != 3 {
		t.Errorf("total = %d, want 3", total)
	}

	if len(got) != 2 {
		t.Fatalf("expected 2 sellers on page, got %d", len(got))
	}

	if got[0].SellerID != second.ID {
		t.Errorf("first seller ID = %d, want %d", got[0].SellerID, second.ID)
	}

	if got[1].SellerID != third.ID {
		t.Errorf("second seller ID = %d, want %d", got[1].SellerID, third.ID)
	}
}

func TestAnalyticsRepository_GetBestPeriod(t *testing.T) {
	pool := newTestPool(t)
	cleanTestDatabase(t, pool)

	repo := NewAnalyticsRepository(pool)
	transactionRepo := NewTransactionRepository(pool)
	ctx := context.Background()

	seller := createTestSeller(t, pool)

	createAnalyticsTestTransaction(
		t, pool, transactionRepo, seller.ID, "100.00", "2026-01-10", domain.PaymentCash,
	)
	createAnalyticsTestTransaction(
		t, pool, transactionRepo, seller.ID, "300.00", "2026-01-20", domain.PaymentCard,
	)
	createAnalyticsTestTransaction(
		t, pool, transactionRepo, seller.ID, "200.00", "2026-02-05", domain.PaymentTransfer,
	)

	from := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)

	got, err := repo.GetBestPeriod(
		ctx,
		seller.ID,
		domain.PeriodMonth,
		from,
		to,
	)
	if err != nil {
		t.Fatalf("GetBestPeriod() error = %v", err)
	}

	if got.StartDate != "2026-01-01" {
		t.Errorf("StartDate = %q, want 2026-01-01", got.StartDate)
	}

	if got.EndDate != "2026-01-31" {
		t.Errorf("EndDate = %q, want 2026-01-31", got.EndDate)
	}

	if !got.TotalAmount.Equal(decimal.RequireFromString("400.00")) {
		t.Errorf("TotalAmount = %s, want 400.00", got.TotalAmount)
	}
}

func TestAnalyticsRepository_GetBestPeriod_NotFound(t *testing.T) {
	pool := newTestPool(t)
	cleanTestDatabase(t, pool)

	repo := NewAnalyticsRepository(pool)

	from := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)

	_, err := repo.GetBestPeriod(
		context.Background(),
		999,
		domain.PeriodMonth,
		from,
		to,
	)

	if !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestAnalyticsRepository_GetBestPeriod_InvalidPeriod(t *testing.T) {
	pool := newTestPool(t)
	cleanTestDatabase(t, pool)

	repo := NewAnalyticsRepository(pool)

	from := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)

	_, err := repo.GetBestPeriod(
		context.Background(),
		1,
		domain.PeriodType("invalid"),
		from,
		to,
	)

	if !errors.Is(err, domain.ErrInvalidInput) {
		t.Errorf("expected ErrInvalidInput, got %v", err)
	}
}

func createAnalyticsTestTransaction(
	t *testing.T,
	pool *pgxpool.Pool,
	repo *TransactionRepository,
	sellerID int64,
	amount string,
	date string,
	paymentType domain.PaymentType,
) {
	t.Helper()

	transaction := &domain.Transaction{
		SellerID:    sellerID,
		Amount:      decimal.RequireFromString(amount),
		PaymentType: paymentType,
	}

	ctx := context.Background()

	if err := repo.Create(ctx, transaction); err != nil {
		t.Fatalf("create test transaction: %v", err)
	}

	_, err := pool.Exec(
		ctx,
		"UPDATE transactions SET transaction_date = $1 WHERE id = $2",
		date,
		transaction.ID,
	)
	if err != nil {
		t.Fatalf("set test transaction date: %v", err)
	}
}
