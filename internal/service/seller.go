package service

import (
	"context"

	"crm-system/internal/domain"
)

// SellerRepository defines database operations for sellers.
type SellerRepository interface {
	Create(ctx context.Context, seller *domain.Seller) error
	GetByID(ctx context.Context, id int64) (*domain.Seller, error)
	GetAll(ctx context.Context) ([]domain.Seller, error)
	Update(ctx context.Context, seller *domain.Seller) error
	Delete(ctx context.Context, id int64) error
}
