package handler

import (
	"context"
	"net/http"
	"strconv"

	"crm-system/internal/domain"
)

type TransactionService interface {
	Create(ctx context.Context, transaction *domain.Transaction) error
	GetByID(ctx context.Context, id int64) (*domain.Transaction, error)
	GetAll(ctx context.Context) ([]domain.Transaction, error)
	Update(ctx context.Context, id int64, transaction *domain.Transaction) error
	Delete(ctx context.Context, id int64) error
}

type TransactionHandler struct {
	service TransactionService
}

func NewTransactionHandler(service TransactionService) *TransactionHandler {
	return &TransactionHandler{
		service: service,
	}
}

// Create creates a new transaction.
// @Summary Create a transaction
// @Description Creates a new transaction for a seller.
// @Tags Transactions
// @Accept json
// @Produce json
// @Param transaction body domain.Transaction true "Transaction data"
// @Success 201 {object} domain.Transaction
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /transactions [post]
func (h *TransactionHandler) Create(w http.ResponseWriter, r *http.Request) {
	var transaction domain.Transaction

	if err := decodeJSON(r, &transaction); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", "Invalid request body")
		return
	}

	if err := h.service.Create(r.Context(), &transaction); err != nil {
		handleError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, transaction)
}

// GetAll returns all transactions.
// @Summary Get all transactions
// @Description Returns a list of all transactions.
// @Tags Transactions
// @Produce json
// @Success 200 {array} domain.Transaction
// @Failure 500 {object} ErrorResponse
// @Router /transactions [get]
func (h *TransactionHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	transactions, err := h.service.GetAll(r.Context())
	if err != nil {
		handleError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, transactions)
}

// GetByID returns a transaction by ID.
// @Summary Get a transaction by ID
// @Description Returns a transaction with the specified ID.
// @Tags Transactions
// @Produce json
// @Param id path int true "Transaction ID"
// @Success 200 {object} domain.Transaction
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /transactions/{id} [get]
func (h *TransactionHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "INVALID_ID", "Invalid transaction ID")
		return
	}

	transaction, err := h.service.GetByID(r.Context(), id)
	if err != nil {
		handleError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, transaction)
}

// Update updates an existing transaction.
// @Summary Update a transaction
// @Description Updates the data of a transaction with the specified ID.
// @Tags Transactions
// @Accept json
// @Produce json
// @Param id path int true "Transaction ID"
// @Param transaction body domain.Transaction true "Updated transaction data"
// @Success 204 "Transaction updated successfully"
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /transactions/{id} [put]
func (h *TransactionHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "INVALID_ID", "Invalid transaction ID")
		return
	}

	var transaction domain.Transaction

	if err := decodeJSON(r, &transaction); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", "Invalid request body")
		return
	}

	if err := h.service.Update(r.Context(), id, &transaction); err != nil {
		handleError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// Delete deletes a transaction.
// @Summary Delete a transaction
// @Description Deletes a transaction with the specified ID.
// @Tags Transactions
// @Produce json
// @Param id path int true "Transaction ID"
// @Success 204 "Transaction deleted successfully"
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /transactions/{id} [delete]
func (h *TransactionHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "INVALID_ID", "Invalid transaction ID")
		return
	}

	if err := h.service.Delete(r.Context(), id); err != nil {
		handleError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
