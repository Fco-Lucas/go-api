package apierr

import (
	"encoding/json"
	"errors"
	"net/http"
)

// APIError representa um erro com semântica HTTP.
// O campo Status não vai no JSON (json:"-"), só Message vai.
type APIError struct {
	Status  int    `json:"-"`
	Message string `json:"message"`
}

func (e *APIError) Error() string {
	return e.Message
}

func New(status int, message string) *APIError {
	return &APIError{Status: status, Message: message}
}

// Erros reutilizáveis — evita criar o mesmo erro em vários lugares.
var (
	ErrNotFound   = New(http.StatusNotFound, "resource not found")
	ErrInternal   = New(http.StatusInternalServerError, "internal server error")
	ErrBadRequest = New(http.StatusBadRequest, "invalid request body")
)

// Write escreve o erro na response HTTP.
// errors.As funciona com erros wrapped via fmt.Errorf("...: %w", err)
// Se não for um *APIError conhecido, cai no 500 para não vazar detalhes internos.
func Write(w http.ResponseWriter, err error) {
	w.Header().Set("Content-Type", "application/json")

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		apiErr = ErrInternal
	}

	w.WriteHeader(apiErr.Status)
	json.NewEncoder(w).Encode(apiErr)
}
