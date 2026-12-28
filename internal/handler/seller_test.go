package handler

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"crm-system/internal/domain"
)

type sellerServiceMock struct {
	createFunc  func(context.Context, *domain.Seller) error
	getByIDFunc func(context.Context, int64) (*domain.Seller, error)
	getAllFunc  func(context.Context) ([]domain.Seller, error)
	updateFunc  func(context.Context, int64, *domain.Seller) error
	deleteFunc  func(context.Context, int64) error
}

func (m *sellerServiceMock) Create(ctx context.Context, seller *domain.Seller) error {
	return m.createFunc(ctx, seller)
}

func (m *sellerServiceMock) GetByID(ctx context.Context, id int64) (*domain.Seller, error) {
	return m.getByIDFunc(ctx, id)
}

func (m *sellerServiceMock) GetAll(ctx context.Context) ([]domain.Seller, error) {
	return m.getAllFunc(ctx)
}

func (m *sellerServiceMock) Update(ctx context.Context, id int64, seller *domain.Seller) error {
	return m.updateFunc(ctx, id, seller)
}

func (m *sellerServiceMock) Delete(ctx context.Context, id int64) error {
	return m.deleteFunc(ctx, id)
}

func newSellerRequest(method, path, body string) *http.Request {
	return httptest.NewRequest(method, path, strings.NewReader(body))
}

func TestSellerHandler_Create(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		serviceErr error
		wantStatus int
	}{
		{
			name:       "success",
			body:       `{"name":"Alice","contact_info":"alice@example.com"}`,
			wantStatus: http.StatusCreated,
		},
		{
			name:       "invalid JSON",
			body:       `{"name":`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "unknown JSON field",
			body:       `{"name":"Alice","unknown":"value"}`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "service conflict",
			body:       `{"name":"Alice","contact_info":"alice@example.com"}`,
			serviceErr: domain.ErrConflict,
			wantStatus: http.StatusConflict,
		},
		{
			name:       "internal service error",
			body:       `{"name":"Alice","contact_info":"alice@example.com"}`,
			serviceErr: errors.New("repository failure"),
			wantStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := &sellerServiceMock{
				createFunc: func(_ context.Context, _ *domain.Seller) error {
					return tt.serviceErr
				},
			}

			handler := NewSellerHandler(service)
			request := newSellerRequest(http.MethodPost, "/api/v1/sellers", tt.body)
			response := httptest.NewRecorder()

			handler.Create(response, request)

			if response.Code != tt.wantStatus {
				t.Fatalf("expected status %d, got %d", tt.wantStatus, response.Code)
			}

			if tt.wantStatus == http.StatusCreated &&
				response.Header().Get("Content-Type") != "application/json" {
				t.Errorf("expected application/json content type, got %q",
					response.Header().Get("Content-Type"))
			}
		})
	}
}

func TestSellerHandler_GetAll(t *testing.T) {
	sellers := []domain.Seller{
		{
			ID:               1,
			Name:             "Alice",
			ContactInfo:      "alice@example.com",
			RegistrationDate: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		},
	}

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
			service := &sellerServiceMock{
				getAllFunc: func(_ context.Context) ([]domain.Seller, error) {
					return sellers, tt.serviceErr
				},
			}

			handler := NewSellerHandler(service)
			request := newSellerRequest(http.MethodGet, "/api/v1/sellers", "")
			response := httptest.NewRecorder()

			handler.GetAll(response, request)

			if response.Code != tt.wantStatus {
				t.Fatalf("expected status %d, got %d", tt.wantStatus, response.Code)
			}
		})
	}
}

func TestSellerHandler_GetByID(t *testing.T) {
	tests := []struct {
		name       string
		id         string
		serviceErr error
		wantStatus int
	}{
		{
			name:       "success",
			id:         "1",
			wantStatus: http.StatusOK,
		},
		{
			name:       "invalid ID",
			id:         "abc",
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "zero ID",
			id:         "0",
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "negative ID",
			id:         "-1",
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "not found",
			id:         "1",
			serviceErr: domain.ErrNotFound,
			wantStatus: http.StatusNotFound,
		},
		{
			name:       "internal service error",
			id:         "1",
			serviceErr: errors.New("repository failure"),
			wantStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := &sellerServiceMock{
				getByIDFunc: func(_ context.Context, id int64) (*domain.Seller, error) {
					if id != 1 {
						t.Errorf("expected ID 1, got %d", id)
					}

					return &domain.Seller{
						ID:          1,
						Name:        "Alice",
						ContactInfo: "alice@example.com",
					}, tt.serviceErr
				},
			}

			handler := NewSellerHandler(service)
			request := newSellerRequest(http.MethodGet, "/api/v1/sellers/"+tt.id, "")
			request.SetPathValue("id", tt.id)
			response := httptest.NewRecorder()

			handler.GetByID(response, request)

			if response.Code != tt.wantStatus {
				t.Fatalf("expected status %d, got %d", tt.wantStatus, response.Code)
			}
		})
	}
}

func TestSellerHandler_Update(t *testing.T) {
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
			body:       `{"name":"Alice","contact_info":"alice@example.com"}`,
			wantStatus: http.StatusNoContent,
		},
		{
			name:       "invalid ID",
			id:         "abc",
			body:       `{"name":"Alice","contact_info":"alice@example.com"}`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "zero ID",
			id:         "0",
			body:       `{"name":"Alice","contact_info":"alice@example.com"}`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "invalid JSON",
			id:         "1",
			body:       `{"name":`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "not found",
			id:         "1",
			body:       `{"name":"Alice","contact_info":"alice@example.com"}`,
			serviceErr: domain.ErrNotFound,
			wantStatus: http.StatusNotFound,
		},
		{
			name:       "conflict",
			id:         "1",
			body:       `{"name":"Alice","contact_info":"alice@example.com"}`,
			serviceErr: domain.ErrConflict,
			wantStatus: http.StatusConflict,
		},
		{
			name:       "internal service error",
			id:         "1",
			body:       `{"name":"Alice","contact_info":"alice@example.com"}`,
			serviceErr: errors.New("repository failure"),
			wantStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := &sellerServiceMock{
				updateFunc: func(_ context.Context, id int64, _ *domain.Seller) error {
					if id != 1 {
						t.Errorf("expected ID 1, got %d", id)
					}

					return tt.serviceErr
				},
			}

			handler := NewSellerHandler(service)
			request := newSellerRequest(http.MethodPut, "/api/v1/sellers/"+tt.id, tt.body)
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

func TestSellerHandler_Delete(t *testing.T) {
	tests := []struct {
		name       string
		id         string
		serviceErr error
		wantStatus int
	}{
		{
			name:       "success",
			id:         "1",
			wantStatus: http.StatusNoContent,
		},
		{
			name:       "invalid ID",
			id:         "abc",
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "zero ID",
			id:         "0",
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "not found",
			id:         "1",
			serviceErr: domain.ErrNotFound,
			wantStatus: http.StatusNotFound,
		},
		{
			name:       "internal service error",
			id:         "1",
			serviceErr: errors.New("repository failure"),
			wantStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := &sellerServiceMock{
				deleteFunc: func(_ context.Context, id int64) error {
					if id != 1 {
						t.Errorf("expected ID 1, got %d", id)
					}

					return tt.serviceErr
				},
			}

			handler := NewSellerHandler(service)
			request := newSellerRequest(http.MethodDelete, "/api/v1/sellers/"+tt.id, "")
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
