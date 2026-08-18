package server

import (
	"net/http"

	"api/internal/product"
)

func New(productHandler *product.Handler) http.Handler {
	mux := http.NewServeMux()
	addRoutes(mux, productHandler)
	return mux
}
