package service

import (
	"context"

	"crm-system/internal/domain"
)

// TransactionRepository defines database operations for transactions.
type TransactionRepository interface {
	Create(ctx context.Context, transaction *domain.Transaction) error
	GetByID(ctx context.Context, id int64) (*domain.Transaction, error)
	GetAll(ctx context.Context) ([]domain.Transaction, error)
	Update(ctx context.Context, transaction *domain.Transaction) error
	Delete(ctx context.Context, id int64) error
}

// SellerReader defines operations for retrieving sellers.
type SellerReader interface {
	GetByID(ctx context.Context, id int64) (*domain.Seller, error)
}
