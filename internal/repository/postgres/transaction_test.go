package postgres

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"

	"crm-system/internal/domain"
)

func createTestSeller(t *testing.T, pool *pgxpool.Pool) *domain.Seller {
	t.Helper()

	seller := &domain.Seller{
		Name:        "John Smith",
		ContactInfo: "john@example.com",
	}

	repo := NewSellerRepository(pool)

	if err := repo.Create(context.Background(), seller); err != nil {
		t.Fatalf("create test seller: %v", err)
	}

	return seller
}

func TestTransactionRepository_Create(t *testing.T) {
	pool := newTestPool(t)
	cleanTestDatabase(t, pool)

	repo := NewTransactionRepository(pool)
	seller := createTestSeller(t, pool)

	transaction := &domain.Transaction{
		SellerID:    seller.ID,
		Amount:      decimal.RequireFromString("1250.75"),
		PaymentType: domain.PaymentCard,
	}

	if err := repo.Create(context.Background(), transaction); err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	if transaction.ID <= 0 {
		t.Errorf("expected positive transaction ID, got %d", transaction.ID)
	}

	if transaction.TransactionDate.IsZero() {
		t.Error("expected transaction date to be set")
	}
}

func TestTransactionRepository_Create_PreservesDecimal(t *testing.T) {
	pool := newTestPool(t)
	cleanTestDatabase(t, pool)

	repo := NewTransactionRepository(pool)
	seller := createTestSeller(t, pool)

	amount := decimal.RequireFromString("1234.56")
	transaction := &domain.Transaction{
		SellerID:    seller.ID,
		Amount:      amount,
		PaymentType: domain.PaymentCash,
	}

	if err := repo.Create(context.Background(), transaction); err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	got, err := repo.GetByID(context.Background(), transaction.ID)
	if err != nil {
		t.Fatalf("GetByID() error = %v", err)
	}

	if !got.Amount.Equal(amount) {
		t.Errorf("Amount = %s, want %s", got.Amount, amount)
	}
}

func TestTransactionRepository_Create_InvalidSeller(t *testing.T) {
	pool := newTestPool(t)
	cleanTestDatabase(t, pool)

	repo := NewTransactionRepository(pool)

	transaction := &domain.Transaction{
		SellerID:    999,
		Amount:      decimal.RequireFromString("100.00"),
		PaymentType: domain.PaymentCard,
	}

	err := repo.Create(context.Background(), transaction)
	if err == nil {
		t.Fatal("expected foreign key constraint error")
	}
}

func TestTransactionRepository_GetByID(t *testing.T) {
	pool := newTestPool(t)
	cleanTestDatabase(t, pool)

	repo := NewTransactionRepository(pool)
	seller := createTestSeller(t, pool)

	transaction := &domain.Transaction{
		SellerID:    seller.ID,
		Amount:      decimal.RequireFromString("500.00"),
		PaymentType: domain.PaymentTransfer,
	}

	if err := repo.Create(context.Background(), transaction); err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	got, err := repo.GetByID(context.Background(), transaction.ID)
	if err != nil {
		t.Fatalf("GetByID() error = %v", err)
	}

	if got.ID != transaction.ID {
		t.Errorf("ID = %d, want %d", got.ID, transaction.ID)
	}

	if got.SellerID != transaction.SellerID {
		t.Errorf("SellerID = %d, want %d", got.SellerID, transaction.SellerID)
	}

	if !got.Amount.Equal(transaction.Amount) {
		t.Errorf("Amount = %s, want %s", got.Amount, transaction.Amount)
	}

	if got.PaymentType != transaction.PaymentType {
		t.Errorf(
			"PaymentType = %s, want %s",
			got.PaymentType,
			transaction.PaymentType,
		)
	}
}

func TestTransactionRepository_GetByID_NotFound(t *testing.T) {
	pool := newTestPool(t)
	cleanTestDatabase(t, pool)

	repo := NewTransactionRepository(pool)

	_, err := repo.GetByID(context.Background(), 999)

	if !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestTransactionRepository_GetAll(t *testing.T) {
	pool := newTestPool(t)
	cleanTestDatabase(t, pool)

	repo := NewTransactionRepository(pool)
	ctx := context.Background()

	transactions, err := repo.GetAll(ctx)
	if err != nil {
		t.Fatalf("GetAll() error = %v", err)
	}

	if transactions == nil {
		t.Fatal("expected non-nil empty slice")
	}

	if len(transactions) != 0 {
		t.Fatalf("expected 0 transactions, got %d", len(transactions))
	}

	seller := createTestSeller(t, pool)

	first := &domain.Transaction{
		SellerID:    seller.ID,
		Amount:      decimal.RequireFromString("100.00"),
		PaymentType: domain.PaymentCash,
	}

	second := &domain.Transaction{
		SellerID:    seller.ID,
		Amount:      decimal.RequireFromString("200.00"),
		PaymentType: domain.PaymentCard,
	}

	if err := repo.Create(ctx, first); err != nil {
		t.Fatalf("Create() first transaction error = %v", err)
	}

	if err := repo.Create(ctx, second); err != nil {
		t.Fatalf("Create() second transaction error = %v", err)
	}

	transactions, err = repo.GetAll(ctx)
	if err != nil {
		t.Fatalf("GetAll() error = %v", err)
	}

	if len(transactions) != 2 {
		t.Fatalf("expected 2 transactions, got %d", len(transactions))
	}

	if transactions[0].ID != first.ID {
		t.Errorf("first transaction ID = %d, want %d", transactions[0].ID, first.ID)
	}

	if transactions[1].ID != second.ID {
		t.Errorf("second transaction ID = %d, want %d", transactions[1].ID, second.ID)
	}
}

func TestTransactionRepository_Update(t *testing.T) {
	pool := newTestPool(t)
	cleanTestDatabase(t, pool)

	repo := NewTransactionRepository(pool)
	seller := createTestSeller(t, pool)

	transaction := &domain.Transaction{
		SellerID:    seller.ID,
		Amount:      decimal.RequireFromString("100.00"),
		PaymentType: domain.PaymentCash,
	}

	if err := repo.Create(context.Background(), transaction); err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	transaction.Amount = decimal.RequireFromString("750.50")
	transaction.PaymentType = domain.PaymentTransfer

	if err := repo.Update(context.Background(), transaction); err != nil {
		t.Fatalf("Update() error = %v", err)
	}

	got, err := repo.GetByID(context.Background(), transaction.ID)
	if err != nil {
		t.Fatalf("GetByID() error = %v", err)
	}

	if !got.Amount.Equal(transaction.Amount) {
		t.Errorf("Amount = %s, want %s", got.Amount, transaction.Amount)
	}

	if got.PaymentType != transaction.PaymentType {
		t.Errorf(
			"PaymentType = %s, want %s",
			got.PaymentType,
			transaction.PaymentType,
		)
	}
}

func TestTransactionRepository_Update_NotFound(t *testing.T) {
	pool := newTestPool(t)
	cleanTestDatabase(t, pool)

	repo := NewTransactionRepository(pool)

	transaction := &domain.Transaction{
		ID:          999,
		SellerID:    1,
		Amount:      decimal.RequireFromString("100.00"),
		PaymentType: domain.PaymentCash,
	}

	err := repo.Update(context.Background(), transaction)

	if !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestTransactionRepository_Delete(t *testing.T) {
	pool := newTestPool(t)
	cleanTestDatabase(t, pool)

	repo := NewTransactionRepository(pool)
	seller := createTestSeller(t, pool)

	transaction := &domain.Transaction{
		SellerID:    seller.ID,
		Amount:      decimal.RequireFromString("100.00"),
		PaymentType: domain.PaymentCash,
	}

	if err := repo.Create(context.Background(), transaction); err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	if err := repo.Delete(context.Background(), transaction.ID); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}

	_, err := repo.GetByID(context.Background(), transaction.ID)
	if !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("expected ErrNotFound after deletion, got %v", err)
	}
}

func TestTransactionRepository_Delete_NotFound(t *testing.T) {
	pool := newTestPool(t)
	cleanTestDatabase(t, pool)

	repo := NewTransactionRepository(pool)

	err := repo.Delete(context.Background(), 999)

	if !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestTransactionRepository_CascadeDelete(t *testing.T) {
	pool := newTestPool(t)
	cleanTestDatabase(t, pool)

	sellerRepo := NewSellerRepository(pool)
	transactionRepo := NewTransactionRepository(pool)

	seller := createTestSeller(t, pool)

	transaction := &domain.Transaction{
		SellerID:    seller.ID,
		Amount:      decimal.RequireFromString("100.00"),
		PaymentType: domain.PaymentCash,
	}

	if err := transactionRepo.Create(context.Background(), transaction); err != nil {
		t.Fatalf("Create() transaction error = %v", err)
	}

	if err := sellerRepo.Delete(context.Background(), seller.ID); err != nil {
		t.Fatalf("Delete() seller error = %v", err)
	}

	_, err := transactionRepo.GetByID(context.Background(), transaction.ID)
	if !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("expected transaction to be deleted by cascade, got %v", err)
	}
}
