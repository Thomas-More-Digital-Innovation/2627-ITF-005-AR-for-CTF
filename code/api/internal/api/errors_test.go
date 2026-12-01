package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestWriteError(t *testing.T) {
	tests := []struct {
		code   ErrorCode
		status int
	}{
		{InvalidRequest, http.StatusBadRequest},
		{Unauthorized, http.StatusUnauthorized},
		{NotFound, http.StatusNotFound},
		{RateLimited, http.StatusTooManyRequests},
		{Internal, http.StatusInternalServerError},
		{"unknown", http.StatusInternalServerError},
	}
	for _, tt := range tests {
		t.Run(string(tt.code), func(t *testing.T) {
			rec := httptest.NewRecorder()
			WriteError(rec, tt.code)
			if rec.Code != tt.status || rec.Header().Get("Content-Type") != "application/json" {
				t.Fatalf("status = %d, content type = %q", rec.Code, rec.Header().Get("Content-Type"))
			}
			if rec.Header().Get("Retry-After") != "" {
				t.Fatal("WriteError set Retry-After")
			}
			var body ErrorBody
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatal(err)
			}
			wantCode := tt.code
			if wantCode == "unknown" {
				wantCode = Internal
			}
			if body.Error != wantCode || body.Message == "" {
				t.Fatalf("body = %+v", body)
			}
		})
	}
}
