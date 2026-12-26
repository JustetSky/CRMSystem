package handler

import "net/http"

func RegisterRoutes(
	mux *http.ServeMux,
	sellerHandler *SellerHandler,
	transactionHandler *TransactionHandler,
) {
	mux.HandleFunc("POST /api/v1/sellers", sellerHandler.Create)
	mux.HandleFunc("GET /api/v1/sellers", sellerHandler.GetAll)
	mux.HandleFunc("GET /api/v1/sellers/{id}", sellerHandler.GetByID)
	mux.HandleFunc("PUT /api/v1/sellers/{id}", sellerHandler.Update)
	mux.HandleFunc("DELETE /api/v1/sellers/{id}", sellerHandler.Delete)

	mux.HandleFunc("POST /api/v1/transactions", transactionHandler.Create)
	mux.HandleFunc("GET /api/v1/transactions", transactionHandler.GetAll)
	mux.HandleFunc("GET /api/v1/transactions/{id}", transactionHandler.GetByID)
	mux.HandleFunc("PUT /api/v1/transactions/{id}", transactionHandler.Update)
	mux.HandleFunc("DELETE /api/v1/transactions/{id}", transactionHandler.Delete)
}
