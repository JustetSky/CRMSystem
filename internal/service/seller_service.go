package service

import (
	"context"
	"fmt"
	"strings"

	"crm-system/internal/domain"
)

// SellerService provides business logic for managing sellers.
type SellerService struct {
	repo SellerRepository
}

// NewSellerService creates a new SellerService.
func NewSellerService(repo SellerRepository) *SellerService {
	return &SellerService{
		repo: repo,
	}
}

// Create validates and creates a new seller.
func (s *SellerService) Create(
	ctx context.Context,
	seller *domain.Seller,
) error {
	if seller == nil {
		return fmt.Errorf("%w: seller is nil", domain.ErrInvalidInput)
	}

	seller.Name = strings.TrimSpace(seller.Name)
	seller.ContactInfo = strings.TrimSpace(seller.ContactInfo)

	if seller.Name == "" {
		return fmt.Errorf("%w: seller name is required", domain.ErrInvalidInput)
	}

	if seller.ContactInfo == "" {
		return fmt.Errorf("%w: seller contact info is required", domain.ErrInvalidInput)
	}

	if err := s.repo.Create(ctx, seller); err != nil {
		return fmt.Errorf("create seller: %w", err)
	}

	return nil
}

// GetByID retrieves a seller by its ID.
func (s *SellerService) GetByID(
	ctx context.Context,
	id int64,
) (*domain.Seller, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: invalid seller id", domain.ErrInvalidInput)
	}

	seller, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get seller: %w", err)
	}

	return seller, nil
}

// GetAll retrieves all sellers.
func (s *SellerService) GetAll(
	ctx context.Context,
) ([]domain.Seller, error) {
	sellers, err := s.repo.GetAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("get sellers: %w", err)
	}

	return sellers, nil
}

// Update validates and updates an existing seller.
func (s *SellerService) Update(
	ctx context.Context,
	id int64,
	seller *domain.Seller,
) error {
	if id <= 0 {
		return fmt.Errorf("%w: invalid seller id", domain.ErrInvalidInput)
	}

	if seller == nil {
		return fmt.Errorf("%w: seller is nil", domain.ErrInvalidInput)
	}

	seller.ID = id
	seller.Name = strings.TrimSpace(seller.Name)
	seller.ContactInfo = strings.TrimSpace(seller.ContactInfo)

	if seller.Name == "" {
		return fmt.Errorf("%w: seller name is required", domain.ErrInvalidInput)
	}

	if seller.ContactInfo == "" {
		return fmt.Errorf("%w: seller contact info is required", domain.ErrInvalidInput)
	}

	if err := s.repo.Update(ctx, seller); err != nil {
		return fmt.Errorf("update seller: %w", err)
	}

	return nil
}

// Delete removes a seller by its ID.
func (s *SellerService) Delete(
	ctx context.Context,
	id int64,
) error {
	if id <= 0 {
		return fmt.Errorf("%w: invalid seller id", domain.ErrInvalidInput)
	}

	if err := s.repo.Delete(ctx, id); err != nil {
		return fmt.Errorf("delete seller: %w", err)
	}

	return nil
}
