package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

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
			var body ErrorBody
			require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
			assert.Equal(t, tt.wantCode, body.Error)
			assert.NotEmpty(t, body.Message)
		})
	}
}

func TestWriteRateLimited(t *testing.T) {
	for _, tt := range []struct {
		name  string
		after time.Duration
		want  string
	}{
		{"whole seconds", 20 * time.Second, "20"},
		{"rounds up", 1500 * time.Millisecond, "2"},
		{"at least one", 0, "1"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			WriteRateLimited(rec, tt.after)
			assert.Equal(t, http.StatusTooManyRequests, rec.Code)
			assert.Equal(t, tt.want, rec.Header().Get("Retry-After"))
			var body ErrorBody
			require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
			assert.Equal(t, RateLimited, body.Error)
		})
	}
}
