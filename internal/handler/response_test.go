package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"crm-system/internal/domain"
)

func TestWriteJSON(t *testing.T) {
	response := httptest.NewRecorder()
	data := map[string]string{"message": "success"}

	writeJSON(response, http.StatusOK, data)

	if response.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, response.Code)
	}

	if response.Header().Get("Content-Type") != "application/json" {
		t.Errorf("expected application/json, got %q", response.Header().Get("Content-Type"))
	}

	var got map[string]string
	if err := json.Unmarshal(response.Body.Bytes(), &got); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if got["message"] != "success" {
		t.Errorf("expected message success, got %q", got["message"])
	}
}

func TestWriteError(t *testing.T) {
	response := httptest.NewRecorder()

	writeError(
		response,
		http.StatusBadRequest,
		"INVALID_REQUEST",
		"Invalid request body",
	)

	if response.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, response.Code)
	}

	var got ErrorResponse
	if err := json.Unmarshal(response.Body.Bytes(), &got); err != nil {
		t.Fatalf("failed to decode error response: %v", err)
	}

	if got.Error.Code != "INVALID_REQUEST" {
		t.Errorf("expected error code INVALID_REQUEST, got %q", got.Error.Code)
	}

	if got.Error.Message != "Invalid request body" {
		t.Errorf("unexpected error message: %q", got.Error.Message)
	}
}

func TestHandleError(t *testing.T) {
	tests := []struct {
		name       string
		err        error
		wantStatus int
		wantCode   string
		wantMsg    string
	}{
		{
			name:       "not found",
			err:        domain.ErrNotFound,
			wantStatus: http.StatusNotFound,
			wantCode:   "NOT_FOUND",
			wantMsg:    "Requested resource not found",
		},
		{
			name:       "invalid input",
			err:        domain.ErrInvalidInput,
			wantStatus: http.StatusBadRequest,
			wantCode:   "VALIDATION_ERROR",
			wantMsg:    "Invalid request data",
		},
		{
			name:       "conflict",
			err:        domain.ErrConflict,
			wantStatus: http.StatusConflict,
			wantCode:   "CONFLICT",
			wantMsg:    "Resource conflict",
		},
		{
			name:       "wrapped not found",
			err:        errors.Join(errors.New("operation failed"), domain.ErrNotFound),
			wantStatus: http.StatusNotFound,
			wantCode:   "NOT_FOUND",
			wantMsg:    "Requested resource not found",
		},
		{
			name:       "internal error",
			err:        errors.New("database connection failed"),
			wantStatus: http.StatusInternalServerError,
			wantCode:   "INTERNAL_ERROR",
			wantMsg:    "Internal server error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := httptest.NewRecorder()

			handleError(response, tt.err)

			if response.Code != tt.wantStatus {
				t.Fatalf("expected status %d, got %d", tt.wantStatus, response.Code)
			}

			var got ErrorResponse
			if err := json.Unmarshal(response.Body.Bytes(), &got); err != nil {
				t.Fatalf("failed to decode response: %v", err)
			}

			if got.Error.Code != tt.wantCode {
				t.Errorf("expected code %q, got %q", tt.wantCode, got.Error.Code)
			}

			if got.Error.Message != tt.wantMsg {
				t.Errorf("expected message %q, got %q", tt.wantMsg, got.Error.Message)
			}
		})
	}
}

func TestDecodeJSON(t *testing.T) {
	tests := []struct {
		name    string
		body    string
		wantErr bool
	}{
		{
			name: "valid JSON",
			body: `{"name":"Alice"}`,
		},
		{
			name:    "invalid JSON",
			body:    `{"name":`,
			wantErr: true,
		},
		{
			name:    "unknown field",
			body:    `{"name":"Alice","unknown":"value"}`,
			wantErr: true,
		},
		{
			name:    "empty body",
			body:    "",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			request := httptest.NewRequest(
				http.MethodPost,
				"/",
				strings.NewReader(tt.body),
			)

			var dst struct {
				Name string `json:"name"`
			}

			err := decodeJSON(request, &dst)

			if (err != nil) != tt.wantErr {
				t.Fatalf("expected error %v, got %v", tt.wantErr, err)
			}

			if !tt.wantErr && dst.Name != "Alice" {
				t.Errorf("expected name Alice, got %q", dst.Name)
			}
		})
	}
}
