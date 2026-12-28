package service

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"crm-system/internal/domain"
)

type sellerRepositoryMock struct {
	createErr  error
	getByID    *domain.Seller
	getByIDErr error
	getAll     []domain.Seller
	getAllErr  error
	updateErr  error
	deleteErr  error

	createCalls  int
	getByIDCalls int
	getAllCalls  int
	updateCalls  int
	deleteCalls  int

	createdSeller *domain.Seller
	updatedSeller *domain.Seller
	deletedID     int64
	requestedID   int64
}

func (m *sellerRepositoryMock) Create(
	_ context.Context,
	seller *domain.Seller,
) error {
	m.createCalls++
	m.createdSeller = seller

	return m.createErr
}

func (m *sellerRepositoryMock) GetByID(
	_ context.Context,
	id int64,
) (*domain.Seller, error) {
	m.getByIDCalls++
	m.requestedID = id

	return m.getByID, m.getByIDErr
}

func (m *sellerRepositoryMock) GetAll(
	_ context.Context,
) ([]domain.Seller, error) {
	m.getAllCalls++

	return m.getAll, m.getAllErr
}

func (m *sellerRepositoryMock) Update(
	_ context.Context,
	seller *domain.Seller,
) error {
	m.updateCalls++
	m.updatedSeller = seller

	return m.updateErr
}

func (m *sellerRepositoryMock) Delete(
	_ context.Context,
	id int64,
) error {
	m.deleteCalls++
	m.deletedID = id

	return m.deleteErr
}

func TestSellerService_Create(t *testing.T) {
	repositoryErr := errors.New("repository failure")

	tests := []struct {
		name      string
		seller    *domain.Seller
		repoErr   error
		wantErr   error
		wantCalls int
	}{
		{
			name: "success",
			seller: &domain.Seller{
				Name:        " John Johnson ",
				ContactInfo: " john@example.com ",
			},
			wantCalls: 1,
		},
		{
			name:    "nil seller",
			wantErr: domain.ErrInvalidInput,
		},
		{
			name: "empty name",
			seller: &domain.Seller{
				ContactInfo: "john@example.com",
			},
			wantErr: domain.ErrInvalidInput,
		},
		{
			name: "empty contact info",
			seller: &domain.Seller{
				Name: "John Johnson",
			},
			wantErr: domain.ErrInvalidInput,
		},
		{
			name: "repository error",
			seller: &domain.Seller{
				Name:        "John Johnson",
				ContactInfo: "john@example.com",
			},
			repoErr:   repositoryErr,
			wantErr:   repositoryErr,
			wantCalls: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &sellerRepositoryMock{
				createErr: tt.repoErr,
			}
			service := NewSellerService(repo)

			err := service.Create(context.Background(), tt.seller)

			if tt.wantErr != nil && !errors.Is(err, tt.wantErr) {
				t.Fatalf("expected error %v, got %v", tt.wantErr, err)
			}

			if tt.wantErr == nil && err != nil {
				t.Fatalf("expected no error, got %v", err)
			}

			if repo.createCalls != tt.wantCalls {
				t.Errorf(
					"expected %d repository calls, got %d",
					tt.wantCalls,
					repo.createCalls,
				)
			}

			if tt.name == "success" {
				if repo.createdSeller.Name != "John Johnson" {
					t.Errorf(
						"expected trimmed name, got %q",
						repo.createdSeller.Name,
					)
				}

				if repo.createdSeller.ContactInfo != "john@example.com" {
					t.Errorf(
						"expected trimmed contact info, got %q",
						repo.createdSeller.ContactInfo,
					)
				}
			}
		})
	}
}

func TestSellerService_GetByID(t *testing.T) {
	expectedSeller := &domain.Seller{
		ID:          1,
		Name:        "John Johnson",
		ContactInfo: "john@example.com",
	}

	repositoryErr := errors.New("repository failure")

	tests := []struct {
		name       string
		id         int64
		repoSeller *domain.Seller
		repoErr    error
		wantSeller *domain.Seller
		wantErr    error
		wantCalls  int
	}{
		{
			name:       "success",
			id:         1,
			repoSeller: expectedSeller,
			wantSeller: expectedSeller,
			wantCalls:  1,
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
			repo := &sellerRepositoryMock{
				getByID:    tt.repoSeller,
				getByIDErr: tt.repoErr,
			}
			service := NewSellerService(repo)

			seller, err := service.GetByID(context.Background(), tt.id)

			if tt.wantErr != nil && !errors.Is(err, tt.wantErr) {
				t.Fatalf("expected error %v, got %v", tt.wantErr, err)
			}

			if tt.wantErr == nil && err != nil {
				t.Fatalf("expected no error, got %v", err)
			}

			if !reflect.DeepEqual(seller, tt.wantSeller) {
				t.Errorf(
					"expected seller %+v, got %+v",
					tt.wantSeller,
					seller,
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

func TestSellerService_GetAll(t *testing.T) {
	expectedSellers := []domain.Seller{
		{
			ID:          1,
			Name:        "John Johnson",
			ContactInfo: "john@example.com",
		},
		{
			ID:          2,
			Name:        "Jane Smith",
			ContactInfo: "jane@example.com",
		},
	}

	repositoryErr := errors.New("repository failure")

	tests := []struct {
		name        string
		repoSellers []domain.Seller
		repoErr     error
		wantSellers []domain.Seller
		wantErr     error
	}{
		{
			name:        "success",
			repoSellers: expectedSellers,
			wantSellers: expectedSellers,
		},
		{
			name:        "empty list",
			repoSellers: []domain.Seller{},
			wantSellers: []domain.Seller{},
		},
		{
			name:    "repository error",
			repoErr: repositoryErr,
			wantErr: repositoryErr,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &sellerRepositoryMock{
				getAll:    tt.repoSellers,
				getAllErr: tt.repoErr,
			}
			service := NewSellerService(repo)

			sellers, err := service.GetAll(context.Background())

			if tt.wantErr != nil && !errors.Is(err, tt.wantErr) {
				t.Fatalf("expected error %v, got %v", tt.wantErr, err)
			}

			if tt.wantErr == nil && err != nil {
				t.Fatalf("expected no error, got %v", err)
			}

			if !reflect.DeepEqual(sellers, tt.wantSellers) {
				t.Errorf(
					"expected sellers %+v, got %+v",
					tt.wantSellers,
					sellers,
				)
			}

			if repo.getAllCalls != 1 {
				t.Errorf(
					"expected 1 repository call, got %d",
					repo.getAllCalls,
				)
			}
		})
	}
}

func TestSellerService_Update(t *testing.T) {
	repositoryErr := errors.New("repository failure")

	tests := []struct {
		name      string
		id        int64
		seller    *domain.Seller
		repoErr   error
		wantErr   error
		wantCalls int
	}{
		{
			name: "success",
			id:   1,
			seller: &domain.Seller{
				Name:        " John Johnson ",
				ContactInfo: " john@example.com ",
			},
			wantCalls: 1,
		},
		{
			name: "zero ID",
			id:   0,
			seller: &domain.Seller{
				Name:        "John Johnson",
				ContactInfo: "john@example.com",
			},
			wantErr: domain.ErrInvalidInput,
		},
		{
			name: "negative ID",
			id:   -1,
			seller: &domain.Seller{
				Name:        "John Johnson",
				ContactInfo: "john@example.com",
			},
			wantErr: domain.ErrInvalidInput,
		},
		{
			name:    "nil seller",
			id:      1,
			wantErr: domain.ErrInvalidInput,
		},
		{
			name: "empty name",
			id:   1,
			seller: &domain.Seller{
				ContactInfo: "john@example.com",
			},
			wantErr: domain.ErrInvalidInput,
		},
		{
			name: "empty contact info",
			id:   1,
			seller: &domain.Seller{
				Name: "John Johnson",
			},
			wantErr: domain.ErrInvalidInput,
		},
		{
			name: "repository error",
			id:   1,
			seller: &domain.Seller{
				Name:        "John Johnson",
				ContactInfo: "john@example.com",
			},
			repoErr:   repositoryErr,
			wantErr:   repositoryErr,
			wantCalls: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &sellerRepositoryMock{
				updateErr: tt.repoErr,
			}
			service := NewSellerService(repo)

			err := service.Update(context.Background(), tt.id, tt.seller)

			if tt.wantErr != nil && !errors.Is(err, tt.wantErr) {
				t.Fatalf("expected error %v, got %v", tt.wantErr, err)
			}

			if tt.wantErr == nil && err != nil {
				t.Fatalf("expected no error, got %v", err)
			}

			if repo.updateCalls != tt.wantCalls {
				t.Errorf(
					"expected %d repository calls, got %d",
					tt.wantCalls,
					repo.updateCalls,
				)
			}

			if tt.name == "success" {
				if repo.updatedSeller.ID != tt.id {
					t.Errorf(
						"expected seller ID %d, got %d",
						tt.id,
						repo.updatedSeller.ID,
					)
				}

				if repo.updatedSeller.Name != "John Johnson" {
					t.Errorf(
						"expected trimmed name, got %q",
						repo.updatedSeller.Name,
					)
				}

				if repo.updatedSeller.ContactInfo != "john@example.com" {
					t.Errorf(
						"expected trimmed contact info, got %q",
						repo.updatedSeller.ContactInfo,
					)
				}
			}
		})
	}
}

func TestSellerService_Delete(t *testing.T) {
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
			repo := &sellerRepositoryMock{
				deleteErr: tt.repoErr,
			}
			service := NewSellerService(repo)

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
				t.Errorf(
					"expected deleted ID %d, got %d",
					tt.id,
					repo.deletedID,
				)
			}
		})
	}
}
