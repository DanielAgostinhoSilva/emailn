package router

import (
	"emailn/internal/commons/domain"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"
)

type ErrorsSuite struct {
	suite.Suite
}

func (s *ErrorsSuite) TestWriteErrorTranslatesError() {
	tests := []struct {
		err     error
		status  int
		message string
	}{
		{fmt.Errorf("wrapped: %w", domain.NewValidationError("invalid")), http.StatusBadRequest, "wrapped: invalid"},
		{domain.NewNotFoundError("missing"), http.StatusNotFound, "missing"},
		{domain.NewConflictError("conflict"), http.StatusConflict, "conflict"},
		{errors.New("database unavailable"), http.StatusInternalServerError, "internal server error"},
	}
	for _, tt := range tests {
		s.Run(tt.message, func() {
			rec := httptest.NewRecorder()

			WriteError(rec, tt.err)

			s.Equal(tt.status, rec.Code)
			s.Equal("application/json", rec.Header().Get("Content-Type"))
			var body errorResponse
			s.Require().NoError(json.Unmarshal(rec.Body.Bytes(), &body))
			s.Equal(tt.status, body.Status)
			s.Equal(http.StatusText(tt.status), body.Title)
			s.Equal(tt.message, body.Detail)
			s.WithinDuration(time.Now(), body.Timestamp, time.Minute)
		})
	}
}

func TestErrorsSuite(t *testing.T) {
	suite.Run(t, new(ErrorsSuite))
}
