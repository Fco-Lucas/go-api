package server

import (
	"encoding/json"
	"net/http"
	"time"

	"api/internal/product"
)

func addRoutes(mux *http.ServeMux, productHandler *product.Handler) {
	// Health check — não passa por nenhuma camada de negócio.
	mux.HandleFunc("GET /health", handleHealth)

	// Produtos
	mux.HandleFunc("GET /products", productHandler.List)
	mux.HandleFunc("GET /products/{id}", productHandler.GetByID)
	mux.HandleFunc("POST /products", productHandler.Create)
	mux.HandleFunc("PUT /products/{id}", productHandler.Update)
	mux.HandleFunc("DELETE /products/{id}", productHandler.Delete)
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"status": "ok",
		"time":   time.Now().UTC().Format(time.RFC3339),
	})
}
