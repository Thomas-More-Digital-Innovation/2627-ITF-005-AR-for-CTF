package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const testDeviceID = "12345678-1234-1234-1234-123456789abc"

func participantRequest(router http.Handler, match string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, "/booths", nil)
	req.Header.Set(DeviceIDHeader, testDeviceID)
	if match != "" {
		req.Header.Set("If-None-Match", match)
	}
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func TestParticipantBooths(t *testing.T) {
	booths := []Booth{{ID: 1, Token: "secret", TokenHash: "hash", Question: "Question", AcceptedAnswers: []string{"yes"}, Flag: "CTF{yes}", Presentation: "flag"}}
	router := NewRouter(fakeStore{list: func(context.Context) ([]Booth, error) { return booths, nil }}, "", "", allowAll{})
	first := participantRequest(router, "")
	require.Equal(t, http.StatusOK, first.Code)
	var body []map[string]any
	require.NoError(t, json.Unmarshal(first.Body.Bytes(), &body))
	require.Len(t, body, 1)
	assert.Equal(t, map[string]any{"id": float64(1), "tokenHash": "hash", "question": "Question", "presentation": "flag"}, body[0])
	tag := first.Header().Get("ETag")
	assert.Equal(t, ETag(first.Body.Bytes()), tag)
	assert.Equal(t, tag, participantRequest(router, "").Header().Get("ETag"))
	for _, match := range []string{tag, `"other", ` + tag + `, "else"`, "*"} {
		rec := participantRequest(router, match)
		assert.Equal(t, http.StatusNotModified, rec.Code)
		assert.Empty(t, rec.Body.String())
	}
	booths[0].Question = "Changed"
	changed := participantRequest(router, tag)
	assert.Equal(t, http.StatusOK, changed.Code)
	assert.NotEqual(t, tag, changed.Header().Get("ETag"))
}

func TestParticipantBoothsEmptyAndErrors(t *testing.T) {
	for _, tt := range []struct {
		name string
		list func(context.Context) ([]Booth, error)
		want int
	}{
		{"empty", nil, http.StatusOK},
		{"store error", func(context.Context) ([]Booth, error) { return nil, errors.New("secret detail") }, http.StatusInternalServerError},
		{"panic", func(context.Context) ([]Booth, error) { panic("boom") }, http.StatusInternalServerError},
	} {
		t.Run(tt.name, func(t *testing.T) {
			rec := participantRequest(NewRouter(fakeStore{list: tt.list}, "", "", allowAll{}), "")
			assert.Equal(t, tt.want, rec.Code)
			if tt.want == http.StatusOK {
				assert.JSONEq(t, `[]`, rec.Body.String())
			} else {
				assert.Contains(t, rec.Body.String(), `"error":"internal"`)
				assert.NotContains(t, rec.Body.String(), "secret detail")
			}
		})
	}
}

func TestParticipantDeviceID(t *testing.T) {
	for _, id := range []string{"", "invalid"} {
		req := httptest.NewRequest(http.MethodGet, "/booths", nil)
		req.Header.Set(DeviceIDHeader, id)
		rec := httptest.NewRecorder()
		NewRouter(fakeStore{}, "", "", allowAll{}).ServeHTTP(rec, req)
		assert.Equal(t, http.StatusBadRequest, rec.Code)
		assert.Contains(t, rec.Body.String(), `"error":"invalid_request"`)
	}
}
