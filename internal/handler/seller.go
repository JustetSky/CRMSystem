package handler

import (
	"context"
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

// Create creates a new seller.
// @Summary Create a seller
// @Description Creates a new seller.
// @Tags Sellers
// @Accept json
// @Produce json
// @Param seller body domain.Seller true "Seller data"
// @Success 201 {object} domain.Seller
// @Failure 400 {object} ErrorResponse
// @Failure 409 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /sellers [post]
func (h *SellerHandler) Create(w http.ResponseWriter, r *http.Request) {
	var seller domain.Seller

	if err := decodeJSON(r, &seller); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", "Invalid request body")
		return
	}

	if err := h.service.Create(r.Context(), &seller); err != nil {
		handleError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, seller)
}

// GetAll returns all sellers.
// @Summary Get all sellers
// @Description Returns a list of all sellers.
// @Tags Sellers
// @Produce json
// @Success 200 {array} domain.Seller
// @Failure 500 {object} ErrorResponse
// @Router /sellers [get]
func (h *SellerHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	sellers, err := h.service.GetAll(r.Context())
	if err != nil {
		handleError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, sellers)
}

// GetByID returns a seller by ID.
// @Summary Get a seller by ID
// @Description Returns a seller with the specified ID.
// @Tags Sellers
// @Produce json
// @Param id path int true "Seller ID"
// @Success 200 {object} domain.Seller
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /sellers/{id} [get]
func (h *SellerHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "INVALID_ID", "Invalid seller ID")
		return
	}

	seller, err := h.service.GetByID(r.Context(), id)
	if err != nil {
		handleError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, seller)
}

// Update updates an existing seller.
// @Summary Update a seller
// @Description Updates the data of a seller with the specified ID.
// @Tags Sellers
// @Accept json
// @Produce json
// @Param id path int true "Seller ID"
// @Param seller body domain.Seller true "Updated seller data"
// @Success 204 "Seller updated successfully"
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 409 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /sellers/{id} [put]
func (h *SellerHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "INVALID_ID", "Invalid seller ID")
		return
	}

	var seller domain.Seller

	if err := decodeJSON(r, &seller); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", "Invalid request body")
		return
	}

	if err := h.service.Update(r.Context(), id, &seller); err != nil {
		handleError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// Delete deletes a seller.
// @Summary Delete a seller
// @Description Deletes a seller with the specified ID. Related transactions are deleted as well.
// @Tags Sellers
// @Produce json
// @Param id path int true "Seller ID"
// @Success 204 "Seller deleted successfully"
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /sellers/{id} [delete]
func (h *SellerHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "INVALID_ID", "Invalid seller ID")
		return
	}

	if err := h.service.Delete(r.Context(), id); err != nil {
		handleError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
