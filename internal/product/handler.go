package product

import (
	"encoding/json"
	"net/http"

	"api/internal/apierr"

	"github.com/go-playground/validator/v10"
)

var validate = validator.New()

type Handler struct {
	service Service
}

func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	products, err := h.service.List(r.Context())
	if err != nil {
		apierr.Write(w, err)
		return
	}

	writeJSON(w, http.StatusOK, products)
}

func (h *Handler) GetByID(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	product, err := h.service.GetByID(r.Context(), id)
	if err != nil {
		apierr.Write(w, err)
		return
	}

	writeJSON(w, http.StatusOK, product)
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var req CreateProductRequest

	// Tenta deserializar o body para o DTO de entrada.
	// Se o body vier malformado (ex: JSON inválido), retorna 400.
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		apierr.Write(w, apierr.ErrBadRequest)
		return
	}

	// Valida os campos do DTO usando as tags do types.go.
	// Se falhar, retorna 422 com a mensagem do validator.
	if err := validate.Struct(req); err != nil {
		apierr.Write(w, apierr.New(http.StatusUnprocessableEntity, err.Error()))
		return
	}

	product, err := h.service.Create(r.Context(), req)
	if err != nil {
		apierr.Write(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, product)
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	var req UpdateProductRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		apierr.Write(w, apierr.ErrBadRequest)
		return
	}

	if err := validate.Struct(req); err != nil {
		apierr.Write(w, apierr.New(http.StatusUnprocessableEntity, err.Error()))
		return
	}

	product, err := h.service.Update(r.Context(), id, req)
	if err != nil {
		apierr.Write(w, err)
		return
	}

	writeJSON(w, http.StatusOK, product)
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	if err := h.service.Delete(r.Context(), id); err != nil {
		apierr.Write(w, err)
		return
	}

	// 204 — sucesso sem body de resposta.
	w.WriteHeader(http.StatusNoContent)
}

// writeJSON é um helper privado do pacote — não vaza para fora.
// Centraliza a escrita de JSON para não repetir os mesmos 3 passos em todo handler.
func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}
