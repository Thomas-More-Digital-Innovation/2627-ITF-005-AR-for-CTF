package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWriteError(t *testing.T) {
	tests := []struct {
		code     ErrorCode
		status   int
		wantCode ErrorCode
	}{
		{InvalidRequest, http.StatusBadRequest, InvalidRequest},
		{Unauthorized, http.StatusUnauthorized, Unauthorized},
		{NotFound, http.StatusNotFound, NotFound},
		{RateLimited, http.StatusTooManyRequests, RateLimited},
		{Internal, http.StatusInternalServerError, Internal},
		{"unknown", http.StatusInternalServerError, Internal},
	}
	for _, tt := range tests {
		t.Run(string(tt.code), func(t *testing.T) {
			rec := httptest.NewRecorder()
			WriteError(rec, tt.code)
			assert.Equal(t, tt.status, rec.Code)
			assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))
			assert.Empty(t, rec.Header().Get("Retry-After"))
			var body ErrorBody
			require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
			assert.Equal(t, tt.wantCode, body.Error)
			assert.NotEmpty(t, body.Message)
		})
	}
}
