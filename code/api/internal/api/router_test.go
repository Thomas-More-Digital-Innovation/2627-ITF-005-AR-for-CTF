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
			NewRouter(fakeStore{}, tt.secret).ServeHTTP(rec, req)
			assert.Equal(t, tt.status, rec.Code)
			assert.JSONEq(t, `{"error":"`+string(tt.code)+`","message":"`+errorInfos[tt.code].message+`"}`, rec.Body.String())
		})
	}
}

func TestRecoverPanic(t *testing.T) {
	handler := recoverPanic(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { panic("boom") }))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	assert.Equal(t, http.StatusInternalServerError, rec.Code)
	assert.Contains(t, rec.Body.String(), `"error":"internal"`)
}

func TestRequireDeviceID(t *testing.T) {
	handler := requireDeviceID(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	for _, tt := range []struct {
		id   string
		want int
	}{
		{"", http.StatusBadRequest},
		{"bad", http.StatusBadRequest},
		{"12345678-1234-1234-1234-123456789abc", http.StatusNoContent},
	} {
		req := httptest.NewRequest(http.MethodGet, "/booths", nil)
		req.Header.Set(DeviceIDHeader, tt.id)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		assert.Equal(t, tt.want, rec.Code)
	}
}

func TestWriteJSON(t *testing.T) {
	rec := httptest.NewRecorder()
	writeJSON(rec, http.StatusCreated, []string{})
	assert.Equal(t, http.StatusCreated, rec.Code)
	assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))
	assert.JSONEq(t, `[]`, rec.Body.String())
}
