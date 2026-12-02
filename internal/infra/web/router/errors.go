package router

import (
	"emailn/internal/commons/domain"
	"encoding/json"
	"errors"
	"net/http"
	"time"
)

type errorResponse struct {
	Status    int       `json:"status"`
	Timestamp time.Time `json:"timestamp"`
	Title     string    `json:"title"`
	Detail    string    `json:"detail"`
}

// WriteError traduz err para uma resposta HTTP em JSON. Não registra log: isso já é
// feito por application.WithLogging.
func WriteError(w http.ResponseWriter, err error) {
	status := statusFor(err)
	detail := err.Error()
	if status == http.StatusInternalServerError {
		detail = "internal server error" // não expõe detalhes internos ao cliente
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(errorResponse{
		Status:    status,
		Timestamp: time.Now().UTC(),
		Title:     http.StatusText(status),
		Detail:    detail,
	})
}

func statusFor(err error) int {
	switch {
	case errors.Is(err, domain.ErrValidation):
		return http.StatusBadRequest
	case errors.Is(err, domain.ErrNotFound):
		return http.StatusNotFound
	case errors.Is(err, domain.ErrConflict):
		return http.StatusConflict
	default:
		return http.StatusInternalServerError
	}
}
