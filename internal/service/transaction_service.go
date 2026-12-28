package service

import (
	"context"
	"fmt"

	"crm-system/internal/domain"
)

// TransactionService provides business logic for managing transactions.
type TransactionService struct {
	repo         TransactionRepository
	sellerReader SellerReader
}

// NewTransactionService creates a new TransactionService.
func NewTransactionService(
	repo TransactionRepository,
	sellerReader SellerReader,
) *TransactionService {
	return &TransactionService{
		repo:         repo,
		sellerReader: sellerReader,
	}
}

// Create validates and creates a new transaction.
func (s *TransactionService) Create(
	ctx context.Context,
	transaction *domain.Transaction,
) error {
	if transaction == nil {
		return fmt.Errorf("%w: transaction is nil", domain.ErrInvalidInput)
	}

	if err := s.validate(ctx, transaction); err != nil {
		return err
	}

	if err := s.repo.Create(ctx, transaction); err != nil {
		return fmt.Errorf("create transaction: %w", err)
	}

	return nil
}

// GetByID retrieves a transaction by its ID.
func (s *TransactionService) GetByID(
	ctx context.Context,
	id int64,
) (*domain.Transaction, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: invalid transaction id", domain.ErrInvalidInput)
	}

	transaction, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get transaction: %w", err)
	}

	return transaction, nil
}

// GetAll retrieves all transactions.
func (s *TransactionService) GetAll(
	ctx context.Context,
) ([]domain.Transaction, error) {
	transactions, err := s.repo.GetAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("get transactions: %w", err)
	}

	return transactions, nil
}

// Update validates and updates an existing transaction.
func (s *TransactionService) Update(
	ctx context.Context,
	id int64,
	transaction *domain.Transaction,
) error {
	if id <= 0 {
		return fmt.Errorf("%w: invalid transaction id", domain.ErrInvalidInput)
	}

	if transaction == nil {
		return fmt.Errorf("%w: transaction is nil", domain.ErrInvalidInput)
	}

	transaction.ID = id

	if err := s.validate(ctx, transaction); err != nil {
		return err
	}

	if err := s.repo.Update(ctx, transaction); err != nil {
		return fmt.Errorf("update transaction: %w", err)
	}

	return nil
}

// Delete removes a transaction by its ID.
func (s *TransactionService) Delete(
	ctx context.Context,
	id int64,
) error {
	if id <= 0 {
		return fmt.Errorf("%w: invalid transaction id", domain.ErrInvalidInput)
	}

	if err := s.repo.Delete(ctx, id); err != nil {
		return fmt.Errorf("delete transaction: %w", err)
	}

	return nil
}

func (s *TransactionService) validate(
	ctx context.Context,
	transaction *domain.Transaction,
) error {
	if transaction.SellerID <= 0 {
		return fmt.Errorf("%w: invalid seller id", domain.ErrInvalidInput)
	}

	if !transaction.Amount.IsPositive() {
		return fmt.Errorf("%w: transaction amount must be positive", domain.ErrInvalidInput)
	}

	switch transaction.PaymentType {
	case domain.PaymentCash, domain.PaymentCard, domain.PaymentTransfer:
	default:
		return fmt.Errorf("%w: invalid payment type", domain.ErrInvalidInput)
	}

	if _, err := s.sellerReader.GetByID(ctx, transaction.SellerID); err != nil {
		return fmt.Errorf("validate transaction seller: %w", err)
	}

	return nil
}
