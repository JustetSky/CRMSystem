package handler

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"crm-system/internal/domain"
)

type transactionServiceMock struct {
	createFunc  func(context.Context, *domain.Transaction) error
	getByIDFunc func(context.Context, int64) (*domain.Transaction, error)
	getAllFunc  func(context.Context) ([]domain.Transaction, error)
	updateFunc  func(context.Context, int64, *domain.Transaction) error
	deleteFunc  func(context.Context, int64) error
}

func (m *transactionServiceMock) Create(ctx context.Context, transaction *domain.Transaction) error {
	return m.createFunc(ctx, transaction)
}

func (m *transactionServiceMock) GetByID(ctx context.Context, id int64) (*domain.Transaction, error) {
	return m.getByIDFunc(ctx, id)
}

func (m *transactionServiceMock) GetAll(ctx context.Context) ([]domain.Transaction, error) {
	return m.getAllFunc(ctx)
}

func (m *transactionServiceMock) Update(ctx context.Context, id int64, transaction *domain.Transaction) error {
	return m.updateFunc(ctx, id, transaction)
}

func (m *transactionServiceMock) Delete(ctx context.Context, id int64) error {
	return m.deleteFunc(ctx, id)
}

func TestTransactionHandler_Create(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		serviceErr error
		wantStatus int
	}{
		{
			name:       "success",
			body:       `{"seller_id":1,"amount":"10.50","payment_type":"CASH"}`,
			wantStatus: http.StatusCreated,
		},
		{
			name:       "invalid JSON",
			body:       `{"seller_id":`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "unknown JSON field",
			body:       `{"seller_id":1,"amount":"10.50","payment_type":"CASH","unknown":"value"}`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "invalid input",
			body:       `{"seller_id":1,"amount":"10.50","payment_type":"CASH"}`,
			serviceErr: domain.ErrInvalidInput,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "not found",
			body:       `{"seller_id":1,"amount":"10.50","payment_type":"CASH"}`,
			serviceErr: domain.ErrNotFound,
			wantStatus: http.StatusNotFound,
		},
		{
			name:       "internal service error",
			body:       `{"seller_id":1,"amount":"10.50","payment_type":"CASH"}`,
			serviceErr: errors.New("repository failure"),
			wantStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := &transactionServiceMock{
				createFunc: func(_ context.Context, _ *domain.Transaction) error {
					return tt.serviceErr
				},
			}

			handler := NewTransactionHandler(service)
			request := httptest.NewRequest(
				http.MethodPost,
				"/api/v1/transactions",
				strings.NewReader(tt.body),
			)
			response := httptest.NewRecorder()

			handler.Create(response, request)

			if response.Code != tt.wantStatus {
				t.Fatalf("expected status %d, got %d", tt.wantStatus, response.Code)
			}
		})
	}
}

func TestTransactionHandler_GetAll(t *testing.T) {
	tests := []struct {
		name       string
		serviceErr error
		wantStatus int
	}{
		{
			name:       "success",
			wantStatus: http.StatusOK,
		},
		{
			name:       "service error",
			serviceErr: errors.New("repository failure"),
			wantStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := &transactionServiceMock{
				getAllFunc: func(_ context.Context) ([]domain.Transaction, error) {
					return []domain.Transaction{}, tt.serviceErr
				},
			}

			handler := NewTransactionHandler(service)
			request := httptest.NewRequest(http.MethodGet, "/api/v1/transactions", nil)
			response := httptest.NewRecorder()

			handler.GetAll(response, request)

			if response.Code != tt.wantStatus {
				t.Fatalf("expected status %d, got %d", tt.wantStatus, response.Code)
			}
		})
	}
}

func TestTransactionHandler_GetByID(t *testing.T) {
	tests := []struct {
		name       string
		id         string
		serviceErr error
		wantStatus int
	}{
		{name: "success", id: "1", wantStatus: http.StatusOK},
		{name: "invalid ID", id: "abc", wantStatus: http.StatusBadRequest},
		{name: "zero ID", id: "0", wantStatus: http.StatusBadRequest},
		{name: "negative ID", id: "-1", wantStatus: http.StatusBadRequest},
		{name: "not found", id: "1", serviceErr: domain.ErrNotFound, wantStatus: http.StatusNotFound},
		{name: "internal error", id: "1", serviceErr: errors.New("repository failure"), wantStatus: http.StatusInternalServerError},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := &transactionServiceMock{
				getByIDFunc: func(_ context.Context, id int64) (*domain.Transaction, error) {
					if id != 1 {
						t.Errorf("expected ID 1, got %d", id)
					}

					return &domain.Transaction{ID: 1}, tt.serviceErr
				},
			}

			handler := NewTransactionHandler(service)
			request := httptest.NewRequest(http.MethodGet, "/api/v1/transactions/"+tt.id, nil)
			request.SetPathValue("id", tt.id)
			response := httptest.NewRecorder()

			handler.GetByID(response, request)

			if response.Code != tt.wantStatus {
				t.Fatalf("expected status %d, got %d", tt.wantStatus, response.Code)
			}
		})
	}
}

func TestTransactionHandler_Update(t *testing.T) {
	tests := []struct {
		name       string
		id         string
		body       string
		serviceErr error
		wantStatus int
	}{
		{
			name:       "success",
			id:         "1",
			body:       `{"seller_id":1,"amount":"10.50","payment_type":"CASH"}`,
			wantStatus: http.StatusNoContent,
		},
		{
			name:       "invalid ID",
			id:         "abc",
			body:       `{"seller_id":1,"amount":"10.50","payment_type":"CASH"}`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "invalid JSON",
			id:         "1",
			body:       `{"seller_id":`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "not found",
			id:         "1",
			body:       `{"seller_id":1,"amount":"10.50","payment_type":"CASH"}`,
			serviceErr: domain.ErrNotFound,
			wantStatus: http.StatusNotFound,
		},
		{
			name:       "invalid input",
			id:         "1",
			body:       `{"seller_id":1,"amount":"10.50","payment_type":"CASH"}`,
			serviceErr: domain.ErrInvalidInput,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "internal error",
			id:         "1",
			body:       `{"seller_id":1,"amount":"10.50","payment_type":"CASH"}`,
			serviceErr: errors.New("repository failure"),
			wantStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := &transactionServiceMock{
				updateFunc: func(_ context.Context, id int64, _ *domain.Transaction) error {
					if id != 1 {
						t.Errorf("expected ID 1, got %d", id)
					}

					return tt.serviceErr
				},
			}

			handler := NewTransactionHandler(service)
			request := httptest.NewRequest(
				http.MethodPut,
				"/api/v1/transactions/"+tt.id,
				strings.NewReader(tt.body),
			)
			request.SetPathValue("id", tt.id)
			response := httptest.NewRecorder()

			handler.Update(response, request)

			if response.Code != tt.wantStatus {
				t.Fatalf("expected status %d, got %d", tt.wantStatus, response.Code)
			}

			if tt.wantStatus == http.StatusNoContent && response.Body.Len() != 0 {
				t.Errorf("expected empty response body, got %q", response.Body.String())
			}
		})
	}
}

func TestTransactionHandler_Delete(t *testing.T) {
	tests := []struct {
		name       string
		id         string
		serviceErr error
		wantStatus int
	}{
		{name: "success", id: "1", wantStatus: http.StatusNoContent},
		{name: "invalid ID", id: "abc", wantStatus: http.StatusBadRequest},
		{name: "zero ID", id: "0", wantStatus: http.StatusBadRequest},
		{name: "not found", id: "1", serviceErr: domain.ErrNotFound, wantStatus: http.StatusNotFound},
		{name: "internal error", id: "1", serviceErr: errors.New("repository failure"), wantStatus: http.StatusInternalServerError},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := &transactionServiceMock{
				deleteFunc: func(_ context.Context, id int64) error {
					if id != 1 {
						t.Errorf("expected ID 1, got %d", id)
					}

					return tt.serviceErr
				},
			}

			handler := NewTransactionHandler(service)
			request := httptest.NewRequest(http.MethodDelete, "/api/v1/transactions/"+tt.id, nil)
			request.SetPathValue("id", tt.id)
			response := httptest.NewRecorder()

			handler.Delete(response, request)

			if response.Code != tt.wantStatus {
				t.Fatalf("expected status %d, got %d", tt.wantStatus, response.Code)
			}

			if tt.wantStatus == http.StatusNoContent && response.Body.Len() != 0 {
				t.Errorf("expected empty response body, got %q", response.Body.String())
			}
		})
	}
}
