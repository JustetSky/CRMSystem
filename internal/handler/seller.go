package handler

import (
	"context"
	"errors"
	"net/http"
	"strconv"

	"crm-system/internal/domain"
)

type SellerService interface {
	Create(ctx context.Context, seller *domain.Seller) error
	GetByID(ctx context.Context, id int64) (*domain.Seller, error)
	GetAll(ctx context.Context) ([]domain.Seller, error)
	Update(ctx context.Context, id int64, seller *domain.Seller) error
	Delete(ctx context.Context, id int64) error
}

type SellerHandler struct {
	service SellerService
}

func NewSellerHandler(service SellerService) *SellerHandler {
	return &SellerHandler{
		service: service,
	}
}

func (h *SellerHandler) Create(w http.ResponseWriter, r *http.Request) {
	var seller domain.Seller

	if err := decodeJSON(r, &seller); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if err := h.service.Create(r.Context(), &seller); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, seller)
}

func (h *SellerHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	sellers, err := h.service.GetAll(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to get sellers")
		return
	}

	writeJSON(w, http.StatusOK, sellers)
}

func (h *SellerHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "invalid seller id")
		return
	}

	seller, err := h.service.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			writeError(w, http.StatusNotFound, "seller not found")
			return
		}

		writeError(w, http.StatusInternalServerError, "failed to get seller")
		return
	}

	writeJSON(w, http.StatusOK, seller)
}

func (h *SellerHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "invalid seller id")
		return
	}

	var seller domain.Seller

	if err := decodeJSON(r, &seller); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if err := h.service.Update(r.Context(), id, &seller); err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			writeError(w, http.StatusNotFound, "seller not found")
			return
		}

		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{
		"message": "seller updated successfully",
	})
}

func (h *SellerHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "invalid seller id")
		return
	}

	if err := h.service.Delete(r.Context(), id); err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			writeError(w, http.StatusNotFound, "seller not found")
			return
		}

		writeError(w, http.StatusInternalServerError, "failed to delete seller")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
