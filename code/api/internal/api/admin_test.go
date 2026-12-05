package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const validBoothJSON = `{"question":"Question","acceptedAnswers":["yes"],"flag":"CTF{yes}","presentation":"flag"}`

func adminRequest(router http.Handler, method, path, authorization, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if authorization != "" {
		req.Header.Set("Authorization", authorization)
	}
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func TestAdminAuthOnEveryRoute(t *testing.T) {
	router := NewRouter(fakeStore{}, "secret", "", allowAll{})
	for _, route := range []struct{ method, path, body string }{
		{http.MethodGet, "/admin/booths", ""},
		{http.MethodPost, "/admin/booths", validBoothJSON},
		{http.MethodPut, "/admin/booths/1", validBoothJSON},
		{http.MethodDelete, "/admin/booths/1", ""},
	} {
		for _, auth := range []string{"", "Bearer wrong", "Bearer secret-long", "Basic secret"} {
			rec := adminRequest(router, route.method, route.path, auth, route.body)
			assert.Equal(t, http.StatusUnauthorized, rec.Code)
			assert.Equal(t, "Bearer", rec.Header().Get("WWW-Authenticate"))
			assert.Contains(t, rec.Body.String(), `"error":"unauthorized"`)
		}
		rec := adminRequest(router, route.method, route.path, "Bearer secret", route.body)
		assert.NotEqual(t, http.StatusUnauthorized, rec.Code)
	}
	rec := adminRequest(NewRouter(fakeStore{}, "", "", allowAll{}), http.MethodGet, "/admin/booths", "Bearer secret", "")
	assert.Equal(t, http.StatusNotFound, rec.Code)
	assert.Contains(t, rec.Body.String(), `"error":"not_found"`)
	rec = adminRequest(router, http.MethodGet, "/admin/unknown", "Bearer secret", "")
	assert.Equal(t, http.StatusNotFound, rec.Code)
	assert.Contains(t, rec.Body.String(), `"error":"not_found"`)
}

func TestAdminList(t *testing.T) {
	booth := Booth{ID: 1, Token: "secret", Question: "Question", AcceptedAnswers: nil, Flag: "CTF{yes}", Presentation: "flag"}
	router := NewRouter(fakeStore{list: func(context.Context) ([]Booth, error) { return []Booth{booth}, nil }}, "secret", "", allowAll{})
	rec := adminRequest(router, http.MethodGet, "/admin/booths", "Bearer secret", "")
	require.Equal(t, http.StatusOK, rec.Code)
	var body []AdminBooth
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	require.Len(t, body, 1)
	assert.Equal(t, "arctf://b/secret", body[0].Payload)
	assert.Equal(t, []string{}, body[0].AcceptedAnswers)
	empty := adminRequest(NewRouter(fakeStore{}, "secret", "", allowAll{}), http.MethodGet, "/admin/booths", "Bearer secret", "")
	assert.JSONEq(t, `[]`, empty.Body.String())
}

func TestAdminCreateAndUpdate(t *testing.T) {
	var createdToken string
	store := fakeStore{
		create: func(_ context.Context, token string, in BoothInput) (Booth, error) {
			createdToken = token
			return Booth{ID: 1, Token: token, Question: in.Question, AcceptedAnswers: in.AcceptedAnswers, Flag: in.Flag, Presentation: in.Presentation}, nil
		},
		update: func(_ context.Context, id int64, in BoothInput) (Booth, error) {
			assert.Equal(t, int64(1), id)
			return Booth{ID: id, Token: "existing", Question: in.Question, AcceptedAnswers: in.AcceptedAnswers, Flag: in.Flag, Presentation: in.Presentation}, nil
		},
	}
	router := NewRouter(store, "secret", "", allowAll{})
	created := adminRequest(router, http.MethodPost, "/admin/booths", "Bearer secret", validBoothJSON)
	require.Equal(t, http.StatusCreated, created.Code)
	assert.Len(t, createdToken, 22)
	var body AdminBooth
	require.NoError(t, json.Unmarshal(created.Body.Bytes(), &body))
	assert.Equal(t, Payload(createdToken), body.Payload)
	updated := adminRequest(router, http.MethodPut, "/admin/booths/1", "Bearer secret", validBoothJSON)
	assert.Equal(t, http.StatusOK, updated.Code)
	assert.Contains(t, updated.Body.String(), `"payload":"arctf://b/existing"`)
}

func TestAdminDelete(t *testing.T) {
	called := false
	router := NewRouter(fakeStore{delete: func(_ context.Context, id int64) error {
		assert.Equal(t, int64(1), id)
		called = true
		return nil
	}}, "secret", "", allowAll{})
	rec := adminRequest(router, http.MethodDelete, "/admin/booths/1", "Bearer secret", "")
	assert.Equal(t, http.StatusNoContent, rec.Code)
	assert.Empty(t, rec.Body.String())
	assert.True(t, called)
}

func TestAdminInvalidBodies(t *testing.T) {
	for _, body := range []string{
		validBoothJSON + strings.Repeat(" ", int(MaxBodyBytes)),
		`{"question":"Question","acceptedAnswers":["yes"],"flag":"CTF{yes}","presentation":"flag","other":1}`,
		validBoothJSON + ` {}`,
		`{"question":"Question","acceptedAnswers":["yes"],"flag":" ","presentation":"flag"}`,
		`{"question":"Question","acceptedAnswers":["yes"],"flag":" CTF{yes}","presentation":"flag"}`,
	} {
		for _, method := range []string{http.MethodPost, http.MethodPut} {
			path := "/admin/booths"
			if method == http.MethodPut {
				path += "/1"
			}
			rec := adminRequest(NewRouter(fakeStore{}, "secret", "", allowAll{}), method, path, "Bearer secret", body)
			assert.Equal(t, http.StatusBadRequest, rec.Code)
			assert.Contains(t, rec.Body.String(), `"error":"invalid_request"`)
		}
	}
}

func TestAdminInvalidIDs(t *testing.T) {
	for _, id := range []string{"abc", "0", "-1", ""} {
		for _, method := range []string{http.MethodPut, http.MethodDelete} {
			rec := adminRequest(NewRouter(fakeStore{}, "secret", "", allowAll{}), method, "/admin/booths/"+id, "Bearer secret", validBoothJSON)
			assert.Equal(t, http.StatusNotFound, rec.Code)
			assert.Contains(t, rec.Body.String(), `"error":"not_found"`)
		}
	}
}

func TestAdminStoreErrors(t *testing.T) {
	for _, storeErr := range []error{ErrNotFound, errors.New("secret detail")} {
		store := fakeStore{
			update: func(context.Context, int64, BoothInput) (Booth, error) { return Booth{}, storeErr },
			delete: func(context.Context, int64) error { return storeErr },
		}
		for _, method := range []string{http.MethodPut, http.MethodDelete} {
			rec := adminRequest(NewRouter(store, "secret", "", allowAll{}), method, "/admin/booths/1", "Bearer secret", validBoothJSON)
			want := http.StatusInternalServerError
			if errors.Is(storeErr, ErrNotFound) {
				want = http.StatusNotFound
			}
			assert.Equal(t, want, rec.Code)
			assert.NotContains(t, rec.Body.String(), "secret detail")
		}
	}
}
