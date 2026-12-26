package service

import (
	"context"
	"fmt"

	"crm-system/internal/domain"
)

type TransactionService struct {
	repo         TransactionRepository
	sellerReader SellerReader
}

func NewTransactionService(
	repo TransactionRepository,
	sellerReader SellerReader,
) *TransactionService {
	return &TransactionService{
		repo:         repo,
		sellerReader: sellerReader,
	}
}

func (s *TransactionService) Create(
	ctx context.Context,
	transaction *domain.Transaction,
) error {
	if transaction == nil {
		return fmt.Errorf("transaction is nil")
	}

	if err := s.validate(ctx, transaction); err != nil {
		return err
	}

	if err := s.repo.Create(ctx, transaction); err != nil {
		return fmt.Errorf("create transaction: %w", err)
	}

	return nil
}

func (s *TransactionService) GetByID(
	ctx context.Context,
	id int64,
) (*domain.Transaction, error) {
	if id <= 0 {
		return nil, fmt.Errorf("invalid transaction id")
	}

	transaction, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get transaction: %w", err)
	}

	return transaction, nil
}

func (s *TransactionService) GetAll(
	ctx context.Context,
) ([]domain.Transaction, error) {
	transactions, err := s.repo.GetAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("get transactions: %w", err)
	}

	return transactions, nil
}

func (s *TransactionService) Update(
	ctx context.Context,
	id int64,
	transaction *domain.Transaction,
) error {
	if id <= 0 {
		return fmt.Errorf("invalid transaction id")
	}

	if transaction == nil {
		return fmt.Errorf("transaction is nil")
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

func (s *TransactionService) Delete(ctx context.Context, id int64) error {
	if id <= 0 {
		return fmt.Errorf("invalid transaction id")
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
		return fmt.Errorf("invalid seller id")
	}

	if !transaction.Amount.IsPositive() {
		return fmt.Errorf("transaction amount must be positive")
	}

	switch transaction.PaymentType {
	case domain.PaymentCash, domain.PaymentCard, domain.PaymentTransfer:
	default:
		return fmt.Errorf("invalid payment type")
	}

	if _, err := s.sellerReader.GetByID(ctx, transaction.SellerID); err != nil {
		return fmt.Errorf("validate transaction seller: %w", err)
	}

	return nil
}
