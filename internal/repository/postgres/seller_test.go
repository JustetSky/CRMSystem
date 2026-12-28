package postgres

import (
	"context"
	"errors"
	"testing"

	"crm-system/internal/domain"
)

func TestSellerRepository_Create(t *testing.T) {
	pool := newTestPool(t)
	cleanTestDatabase(t, pool)

	repo := NewSellerRepository(pool)
	ctx := context.Background()

	seller := &domain.Seller{
		Name:        "John Smith",
		ContactInfo: "john@example.com",
	}

	if err := repo.Create(ctx, seller); err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	if seller.ID <= 0 {
		t.Errorf("expected positive seller ID, got %d", seller.ID)
	}

	if seller.RegistrationDate.IsZero() {
		t.Error("expected registration date to be set")
	}
}

func TestSellerRepository_GetByID(t *testing.T) {
	pool := newTestPool(t)
	cleanTestDatabase(t, pool)

	repo := NewSellerRepository(pool)
	ctx := context.Background()

	created := &domain.Seller{
		Name:        "John Smith",
		ContactInfo: "john@example.com",
	}

	if err := repo.Create(ctx, created); err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	got, err := repo.GetByID(ctx, created.ID)
	if err != nil {
		t.Fatalf("GetByID() error = %v", err)
	}

	if got.ID != created.ID {
		t.Errorf("ID = %d, want %d", got.ID, created.ID)
	}

	if got.Name != created.Name {
		t.Errorf("Name = %q, want %q", got.Name, created.Name)
	}

	if got.ContactInfo != created.ContactInfo {
		t.Errorf(
			"ContactInfo = %q, want %q",
			got.ContactInfo,
			created.ContactInfo,
		)
	}

	if !got.RegistrationDate.Equal(created.RegistrationDate) {
		t.Errorf(
			"RegistrationDate = %v, want %v",
			got.RegistrationDate,
			created.RegistrationDate,
		)
	}
}

func TestSellerRepository_GetByID_NotFound(t *testing.T) {
	pool := newTestPool(t)
	cleanTestDatabase(t, pool)

	repo := NewSellerRepository(pool)

	_, err := repo.GetByID(context.Background(), 999)

	if !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestSellerRepository_GetAll(t *testing.T) {
	pool := newTestPool(t)
	cleanTestDatabase(t, pool)

	repo := NewSellerRepository(pool)
	ctx := context.Background()

	sellers, err := repo.GetAll(ctx)
	if err != nil {
		t.Fatalf("GetAll() error = %v", err)
	}

	if sellers == nil {
		t.Fatal("expected non-nil empty slice")
	}

	if len(sellers) != 0 {
		t.Fatalf("expected 0 sellers, got %d", len(sellers))
	}

	first := &domain.Seller{
		Name:        "John Smith",
		ContactInfo: "john@example.com",
	}

	second := &domain.Seller{
		Name:        "Jane Doe",
		ContactInfo: "jane@example.com",
	}

	if err := repo.Create(ctx, first); err != nil {
		t.Fatalf("Create() first seller error = %v", err)
	}

	if err := repo.Create(ctx, second); err != nil {
		t.Fatalf("Create() second seller error = %v", err)
	}

	sellers, err = repo.GetAll(ctx)
	if err != nil {
		t.Fatalf("GetAll() error = %v", err)
	}

	if len(sellers) != 2 {
		t.Fatalf("expected 2 sellers, got %d", len(sellers))
	}

	if sellers[0].ID != first.ID {
		t.Errorf("first seller ID = %d, want %d", sellers[0].ID, first.ID)
	}

	if sellers[1].ID != second.ID {
		t.Errorf("second seller ID = %d, want %d", sellers[1].ID, second.ID)
	}
}

func TestSellerRepository_Update(t *testing.T) {
	pool := newTestPool(t)
	cleanTestDatabase(t, pool)

	repo := NewSellerRepository(pool)
	ctx := context.Background()

	seller := &domain.Seller{
		Name:        "John Smith",
		ContactInfo: "john@example.com",
	}

	if err := repo.Create(ctx, seller); err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	seller.Name = "John Updated"
	seller.ContactInfo = "updated@example.com"

	if err := repo.Update(ctx, seller); err != nil {
		t.Fatalf("Update() error = %v", err)
	}

	got, err := repo.GetByID(ctx, seller.ID)
	if err != nil {
		t.Fatalf("GetByID() error = %v", err)
	}

	if got.Name != seller.Name {
		t.Errorf("Name = %q, want %q", got.Name, seller.Name)
	}

	if got.ContactInfo != seller.ContactInfo {
		t.Errorf(
			"ContactInfo = %q, want %q",
			got.ContactInfo,
			seller.ContactInfo,
		)
	}
}

func TestSellerRepository_Update_NotFound(t *testing.T) {
	pool := newTestPool(t)
	cleanTestDatabase(t, pool)

	repo := NewSellerRepository(pool)

	seller := &domain.Seller{
		ID:          999,
		Name:        "John Smith",
		ContactInfo: "john@example.com",
	}

	err := repo.Update(context.Background(), seller)

	if !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestSellerRepository_Delete(t *testing.T) {
	pool := newTestPool(t)
	cleanTestDatabase(t, pool)

	repo := NewSellerRepository(pool)
	ctx := context.Background()

	seller := &domain.Seller{
		Name:        "John Smith",
		ContactInfo: "john@example.com",
	}

	if err := repo.Create(ctx, seller); err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	if err := repo.Delete(ctx, seller.ID); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}

	_, err := repo.GetByID(ctx, seller.ID)
	if !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("expected ErrNotFound after deletion, got %v", err)
	}
}

func TestSellerRepository_Delete_NotFound(t *testing.T) {
	pool := newTestPool(t)
	cleanTestDatabase(t, pool)

	repo := NewSellerRepository(pool)

	err := repo.Delete(context.Background(), 999)

	if !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}
