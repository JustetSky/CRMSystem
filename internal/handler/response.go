package handler

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"crm-system/internal/domain"
)

type ErrorResponse struct {
	Error ErrorDetail `json:"error"`
}

type ErrorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("failed to encode JSON response: %v", err)
	}
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, ErrorResponse{
		Error: ErrorDetail{
			Code:    code,
			Message: message,
		},
	})
}

func handleError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrNotFound):
		writeError(
			w,
			http.StatusNotFound,
			"NOT_FOUND",
			"Requested resource not found",
		)

	case errors.Is(err, domain.ErrInvalidInput):
		writeError(
			w,
			http.StatusBadRequest,
			"VALIDATION_ERROR",
			"Invalid request data",
		)

	case errors.Is(err, domain.ErrConflict):
		writeError(
			w,
			http.StatusConflict,
			"CONFLICT",
			"Resource conflict",
		)

	default:
		log.Printf("internal server error: %v", err)

		writeError(
			w,
			http.StatusInternalServerError,
			"INTERNAL_ERROR",
			"Internal server error",
		)
	}
}

func decodeJSON(r *http.Request, dst any) error {
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	return decoder.Decode(dst)
}
