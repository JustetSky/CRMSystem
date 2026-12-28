package service

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"crm-system/internal/domain"

	"github.com/shopspring/decimal"
)

type transactionRepositoryMock struct {
	createErr  error
	getByID    *domain.Transaction
	getByIDErr error
	getAll     []domain.Transaction
	getAllErr  error
	updateErr  error
	deleteErr  error

	createCalls  int
	getByIDCalls int
	getAllCalls  int
	updateCalls  int
	deleteCalls  int

	createdTransaction *domain.Transaction
	updatedTransaction *domain.Transaction
	requestedID        int64
	deletedID          int64
}

func (m *transactionRepositoryMock) Create(
	_ context.Context,
	transaction *domain.Transaction,
) error {
	m.createCalls++
	m.createdTransaction = transaction

	return m.createErr
}

func (m *transactionRepositoryMock) GetByID(
	_ context.Context,
	id int64,
) (*domain.Transaction, error) {
	m.getByIDCalls++
	m.requestedID = id

	return m.getByID, m.getByIDErr
}

func (m *transactionRepositoryMock) GetAll(
	_ context.Context,
) ([]domain.Transaction, error) {
	m.getAllCalls++

	return m.getAll, m.getAllErr
}

func (m *transactionRepositoryMock) Update(
	_ context.Context,
	transaction *domain.Transaction,
) error {
	m.updateCalls++
	m.updatedTransaction = transaction

	return m.updateErr
}

func (m *transactionRepositoryMock) Delete(
	_ context.Context,
	id int64,
) error {
	m.deleteCalls++
	m.deletedID = id

	return m.deleteErr
}

type sellerReaderMock struct {
	seller *domain.Seller
	err    error
	calls  int
	id     int64
}

func (m *sellerReaderMock) GetByID(
	_ context.Context,
	id int64,
) (*domain.Seller, error) {
	m.calls++
	m.id = id

	return m.seller, m.err
}

func validTransaction() *domain.Transaction {
	return &domain.Transaction{
		SellerID:    1,
		Amount:      decimal.NewFromInt(100),
		PaymentType: domain.PaymentCash,
	}
}

func TestTransactionService_Create(t *testing.T) {
	repositoryErr := errors.New("repository failure")
	sellerErr := errors.New("seller not found")

	tests := []struct {
		name            string
		transaction     *domain.Transaction
		sellerErr       error
		repoErr         error
		wantErr         error
		wantRepoCalls   int
		wantSellerCalls int
	}{
		{
			name:            "success",
			transaction:     validTransaction(),
			wantRepoCalls:   1,
			wantSellerCalls: 1,
		},
		{
			name:    "nil transaction",
			wantErr: domain.ErrInvalidInput,
		},
		{
			name: "invalid seller ID",
			transaction: &domain.Transaction{
				SellerID:    0,
				Amount:      decimal.NewFromInt(100),
				PaymentType: domain.PaymentCash,
			},
			wantErr: domain.ErrInvalidInput,
		},
		{
			name: "negative amount",
			transaction: &domain.Transaction{
				SellerID:    1,
				Amount:      decimal.NewFromInt(-100),
				PaymentType: domain.PaymentCash,
			},
			wantErr: domain.ErrInvalidInput,
		},
		{
			name: "zero amount",
			transaction: &domain.Transaction{
				SellerID:    1,
				Amount:      decimal.Zero,
				PaymentType: domain.PaymentCash,
			},
			wantErr: domain.ErrInvalidInput,
		},
		{
			name: "invalid payment type",
			transaction: &domain.Transaction{
				SellerID:    1,
				Amount:      decimal.NewFromInt(100),
				PaymentType: "INVALID",
			},
			wantErr: domain.ErrInvalidInput,
		},
		{
			name:            "seller not found",
			transaction:     validTransaction(),
			sellerErr:       sellerErr,
			wantErr:         sellerErr,
			wantSellerCalls: 1,
		},
		{
			name:            "repository error",
			transaction:     validTransaction(),
			repoErr:         repositoryErr,
			wantErr:         repositoryErr,
			wantRepoCalls:   1,
			wantSellerCalls: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &transactionRepositoryMock{
				createErr: tt.repoErr,
			}
			sellerReader := &sellerReaderMock{
				seller: &domain.Seller{ID: 1},
				err:    tt.sellerErr,
			}
			service := NewTransactionService(repo, sellerReader)

			err := service.Create(context.Background(), tt.transaction)

			if tt.wantErr != nil && !errors.Is(err, tt.wantErr) {
				t.Fatalf("expected error %v, got %v", tt.wantErr, err)
			}
			if tt.wantErr == nil && err != nil {
				t.Fatalf("expected no error, got %v", err)
			}

			if repo.createCalls != tt.wantRepoCalls {
				t.Errorf(
					"expected %d repository calls, got %d",
					tt.wantRepoCalls,
					repo.createCalls,
				)
			}
			if sellerReader.calls != tt.wantSellerCalls {
				t.Errorf(
					"expected %d seller reader calls, got %d",
					tt.wantSellerCalls,
					sellerReader.calls,
				)
			}
		})
	}
}

func TestTransactionService_GetByID(t *testing.T) {
	expected := &domain.Transaction{
		ID:          1,
		SellerID:    1,
		Amount:      decimal.NewFromInt(100),
		PaymentType: domain.PaymentCash,
	}
	repositoryErr := errors.New("repository failure")

	tests := []struct {
		name            string
		id              int64
		repoTransaction *domain.Transaction
		repoErr         error
		wantTransaction *domain.Transaction
		wantErr         error
		wantCalls       int
	}{
		{
			name:            "success",
			id:              1,
			repoTransaction: expected,
			wantTransaction: expected,
			wantCalls:       1,
		},
		{
			name:    "zero ID",
			id:      0,
			wantErr: domain.ErrInvalidInput,
		},
		{
			name:    "negative ID",
			id:      -1,
			wantErr: domain.ErrInvalidInput,
		},
		{
			name:      "repository error",
			id:        1,
			repoErr:   repositoryErr,
			wantErr:   repositoryErr,
			wantCalls: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &transactionRepositoryMock{
				getByID:    tt.repoTransaction,
				getByIDErr: tt.repoErr,
			}
			service := NewTransactionService(repo, &sellerReaderMock{})

			transaction, err := service.GetByID(context.Background(), tt.id)

			if tt.wantErr != nil && !errors.Is(err, tt.wantErr) {
				t.Fatalf("expected error %v, got %v", tt.wantErr, err)
			}
			if tt.wantErr == nil && err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
			if !reflect.DeepEqual(transaction, tt.wantTransaction) {
				t.Errorf(
					"expected transaction %+v, got %+v",
					tt.wantTransaction,
					transaction,
				)
			}
			if repo.getByIDCalls != tt.wantCalls {
				t.Errorf(
					"expected %d repository calls, got %d",
					tt.wantCalls,
					repo.getByIDCalls,
				)
			}
		})
	}
}

func TestTransactionService_GetAll(t *testing.T) {
	expected := []domain.Transaction{
		{
			ID:          1,
			SellerID:    1,
			Amount:      decimal.NewFromInt(100),
			PaymentType: domain.PaymentCash,
		},
	}
	repositoryErr := errors.New("repository failure")

	tests := []struct {
		name             string
		repoTransactions []domain.Transaction
		repoErr          error
		wantTransactions []domain.Transaction
		wantErr          error
	}{
		{
			name:             "success",
			repoTransactions: expected,
			wantTransactions: expected,
		},
		{
			name:             "empty list",
			repoTransactions: []domain.Transaction{},
			wantTransactions: []domain.Transaction{},
		},
		{
			name:    "repository error",
			repoErr: repositoryErr,
			wantErr: repositoryErr,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &transactionRepositoryMock{
				getAll:    tt.repoTransactions,
				getAllErr: tt.repoErr,
			}
			service := NewTransactionService(repo, &sellerReaderMock{})

			transactions, err := service.GetAll(context.Background())

			if tt.wantErr != nil && !errors.Is(err, tt.wantErr) {
				t.Fatalf("expected error %v, got %v", tt.wantErr, err)
			}
			if tt.wantErr == nil && err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
			if !reflect.DeepEqual(transactions, tt.wantTransactions) {
				t.Errorf(
					"expected transactions %+v, got %+v",
					tt.wantTransactions,
					transactions,
				)
			}
			if repo.getAllCalls != 1 {
				t.Errorf("expected 1 repository call, got %d", repo.getAllCalls)
			}
		})
	}
}

func TestTransactionService_Update(t *testing.T) {
	repositoryErr := errors.New("repository failure")

	tests := []struct {
		name            string
		id              int64
		transaction     *domain.Transaction
		sellerErr       error
		repoErr         error
		wantErr         error
		wantRepoCalls   int
		wantSellerCalls int
	}{
		{
			name:            "success",
			id:              1,
			transaction:     validTransaction(),
			wantRepoCalls:   1,
			wantSellerCalls: 1,
		},
		{
			name:        "invalid ID",
			id:          0,
			transaction: validTransaction(),
			wantErr:     domain.ErrInvalidInput,
		},
		{
			name:    "nil transaction",
			id:      1,
			wantErr: domain.ErrInvalidInput,
		},
		{
			name: "invalid transaction data",
			id:   1,
			transaction: &domain.Transaction{
				SellerID:    1,
				Amount:      decimal.Zero,
				PaymentType: domain.PaymentCash,
			},
			wantErr: domain.ErrInvalidInput,
		},
		{
			name:            "seller not found",
			id:              1,
			transaction:     validTransaction(),
			sellerErr:       domain.ErrNotFound,
			wantErr:         domain.ErrNotFound,
			wantSellerCalls: 1,
		},
		{
			name:            "repository error",
			id:              1,
			transaction:     validTransaction(),
			repoErr:         repositoryErr,
			wantErr:         repositoryErr,
			wantRepoCalls:   1,
			wantSellerCalls: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &transactionRepositoryMock{
				updateErr: tt.repoErr,
			}
			sellerReader := &sellerReaderMock{
				seller: &domain.Seller{ID: 1},
				err:    tt.sellerErr,
			}
			service := NewTransactionService(repo, sellerReader)

			err := service.Update(context.Background(), tt.id, tt.transaction)

			if tt.wantErr != nil && !errors.Is(err, tt.wantErr) {
				t.Fatalf("expected error %v, got %v", tt.wantErr, err)
			}
			if tt.wantErr == nil && err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
			if repo.updateCalls != tt.wantRepoCalls {
				t.Errorf(
					"expected %d repository calls, got %d",
					tt.wantRepoCalls,
					repo.updateCalls,
				)
			}
			if sellerReader.calls != tt.wantSellerCalls {
				t.Errorf(
					"expected %d seller reader calls, got %d",
					tt.wantSellerCalls,
					sellerReader.calls,
				)
			}
			if tt.name == "success" && repo.updatedTransaction.ID != tt.id {
				t.Errorf(
					"expected transaction ID %d, got %d",
					tt.id,
					repo.updatedTransaction.ID,
				)
			}
		})
	}
}

func TestTransactionService_Delete(t *testing.T) {
	repositoryErr := errors.New("repository failure")

	tests := []struct {
		name      string
		id        int64
		repoErr   error
		wantErr   error
		wantCalls int
	}{
		{
			name:      "success",
			id:        1,
			wantCalls: 1,
		},
		{
			name:    "zero ID",
			id:      0,
			wantErr: domain.ErrInvalidInput,
		},
		{
			name:    "negative ID",
			id:      -1,
			wantErr: domain.ErrInvalidInput,
		},
		{
			name:      "repository error",
			id:        1,
			repoErr:   repositoryErr,
			wantErr:   repositoryErr,
			wantCalls: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &transactionRepositoryMock{
				deleteErr: tt.repoErr,
			}
			service := NewTransactionService(repo, &sellerReaderMock{})

			err := service.Delete(context.Background(), tt.id)

			if tt.wantErr != nil && !errors.Is(err, tt.wantErr) {
				t.Fatalf("expected error %v, got %v", tt.wantErr, err)
			}
			if tt.wantErr == nil && err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
			if repo.deleteCalls != tt.wantCalls {
				t.Errorf(
					"expected %d repository calls, got %d",
					tt.wantCalls,
					repo.deleteCalls,
				)
			}
			if tt.wantCalls > 0 && repo.deletedID != tt.id {
				t.Errorf("expected deleted ID %d, got %d", tt.id, repo.deletedID)
			}
		})
	}
}
