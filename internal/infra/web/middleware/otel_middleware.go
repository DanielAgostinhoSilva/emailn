package middleware

import (
	"emailn/internal/commons/correlation"
	"net/http"
	"regexp"

	"github.com/google/uuid"
)

const CorrelationIDHeader = "X-Correlation-ID"

// O id vem do cliente e vai para os logs: aceitamos só caracteres seguros e tamanho
// limitado, para que ninguém consiga forjar linhas de log.
var validCorrelationID = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)

// CorrelationID usa o id enviado pelo cliente ou cria um novo, grava no contexto
// (o logger o lê de lá) e devolve na resposta.
func CorrelationID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get(CorrelationIDHeader)
		if !validCorrelationID.MatchString(id) {
			id = uuid.NewString()
		}
		w.Header().Set(CorrelationIDHeader, id)
		next.ServeHTTP(w, r.WithContext(correlation.WithID(r.Context(), id)))
	})
}
