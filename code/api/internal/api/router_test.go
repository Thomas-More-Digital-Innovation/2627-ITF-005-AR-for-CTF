package api

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRouterCatchAll(t *testing.T) {
	for _, tt := range []struct {
		name, method, path, secret, authorization string
		status                                    int
		code                                      ErrorCode
	}{
		{"unknown path", http.MethodGet, "/unknown", "secret", "", 404, NotFound},
		{"wrong method", http.MethodPost, "/booths", "secret", "", 404, NotFound},
		{"admin absent", http.MethodGet, "/admin/booths", "", "Bearer secret", 404, NotFound},
		{"admin unauthorized", http.MethodGet, "/admin/unknown", "secret", "", 401, Unauthorized},
		{"admin root unauthorized", http.MethodGet, "/admin", "secret", "", 401, Unauthorized},
		{"admin root", http.MethodGet, "/admin", "secret", "Bearer secret", 404, NotFound},
		{"admin unknown", http.MethodGet, "/admin/unknown", "secret", "Bearer secret", 404, NotFound},
		{"admin wrong method", http.MethodPatch, "/admin/booths", "secret", "Bearer secret", 404, NotFound},
	} {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, tt.path, nil)
			req.Header.Set("Authorization", tt.authorization)
			rec := httptest.NewRecorder()
			NewRouter(fakeStore{}, tt.secret, "", allowAll{}).ServeHTTP(rec, req)
			assert.Equal(t, tt.status, rec.Code)
			assert.JSONEq(t, `{"error":"`+string(tt.code)+`","message":"`+errorInfos[tt.code].message+`"}`, rec.Body.String())
		})
	}
}

func TestWriteJSON(t *testing.T) {
	rec := httptest.NewRecorder()
	writeJSON(rec, http.StatusCreated, []string{})
	assert.Equal(t, http.StatusCreated, rec.Code)
	assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))
	assert.JSONEq(t, `[]`, rec.Body.String())
}
