package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type allowAll struct{}

func (allowAll) Allow(string) (time.Duration, bool) { return 0, true }

type countingLimiter struct {
	calls int
	deny  bool
}

func (l *countingLimiter) Allow(string) (time.Duration, bool) {
	l.calls++
	if l.deny {
		return 1500 * time.Millisecond, false
	}
	return 0, true
}

const answerToken = "tokenAAAAAAAAAAAAAAAA"

func answerStore() fakeStore {
	return fakeStore{get: func(_ context.Context, id int64) (Booth, error) {
		if id != 1 {
			return Booth{}, ErrNotFound
		}
		return Booth{ID: 1, Token: answerToken, AcceptedAnswers: []string{"wireshark"}, Flag: "CTF{wire}"}, nil
	}}
}

func postAnswerRequest(router http.Handler, path, device, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	if device != "" {
		req.Header.Set(DeviceIDHeader, device)
	}
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func answerBody(token, answer string) string {
	return `{"token":"` + token + `","answer":"` + answer + `"}`
}

func TestPostAnswerResults(t *testing.T) {
	router := NewRouter(answerStore(), "", "staff42", allowAll{})
	tests := []struct{ name, answer, want string }{
		{"correct", "wireshark", `{"correct":true,"flag":"CTF{wire}"}`},
		{"typo within threshold", "Wireshak", `{"correct":true,"flag":"CTF{wire}"}`},
		{"wrong has no flag", "nmap", `{"correct":false}`},
		{"staff override", "staff42", `{"correct":true,"flag":"CTF{wire}"}`},
		{"staff override is exact", "Staff42", `{"correct":false}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := postAnswerRequest(router, "/booths/1/answers", testDeviceID, answerBody(answerToken, tt.answer))
			assert.Equal(t, http.StatusOK, rec.Code)
			assert.JSONEq(t, tt.want, rec.Body.String())
		})
	}
}

func TestPostAnswerOverrideDisabled(t *testing.T) {
	router := NewRouter(answerStore(), "", "", allowAll{})
	rec := postAnswerRequest(router, "/booths/1/answers", testDeviceID, answerBody(answerToken, " "))
	assert.JSONEq(t, `{"correct":false}`, rec.Body.String())
}

func TestPostAnswerNotFoundLooksAlike(t *testing.T) {
	router := NewRouter(answerStore(), "", "", allowAll{})
	var first string
	for _, tt := range []struct{ name, path, token string }{
		{"wrong token", "/booths/1/answers", "other"},
		{"unknown booth", "/booths/2/answers", answerToken},
		{"non numeric id", "/booths/x/answers", answerToken},
		{"zero id", "/booths/0/answers", answerToken},
	} {
		t.Run(tt.name, func(t *testing.T) {
			rec := postAnswerRequest(router, tt.path, testDeviceID, answerBody(tt.token, "wireshark"))
			assert.Equal(t, http.StatusNotFound, rec.Code)
			assert.NotContains(t, rec.Body.String(), "CTF{")
			if first == "" {
				first = rec.Body.String()
			}
			assert.Equal(t, first, rec.Body.String())
		})
	}
}

func TestPostAnswerRateLimited(t *testing.T) {
	router := NewRouter(answerStore(), "", "", &countingLimiter{deny: true})
	rec := postAnswerRequest(router, "/booths/1/answers", testDeviceID, answerBody(answerToken, "wireshark"))
	assert.Equal(t, http.StatusTooManyRequests, rec.Code)
	assert.Equal(t, "2", rec.Header().Get("Retry-After"))
	assert.NotContains(t, rec.Body.String(), "CTF{")
}

func TestPostAnswerAttemptCounting(t *testing.T) {
	long := strings.Repeat("a", 201)
	tests := []struct {
		name, path, body string
		status, calls    int
	}{
		{"wrong token counts", "/booths/1/answers", answerBody("other", "x"), 404, 1},
		{"unknown booth counts", "/booths/2/answers", answerBody(answerToken, "x"), 404, 1},
		{"bad id counts", "/booths/x/answers", answerBody(answerToken, "x"), 404, 1},
		{"wrong answer counts", "/booths/1/answers", answerBody(answerToken, "x"), 200, 1},
		{"empty token", "/booths/1/answers", answerBody("", "x"), 400, 0},
		{"empty answer", "/booths/1/answers", answerBody(answerToken, ""), 400, 0},
		{"answer over 200 runes", "/booths/1/answers", answerBody(answerToken, long), 400, 0},
		{"malformed json", "/booths/1/answers", `{`, 400, 0},
		{"unknown field", "/booths/1/answers", `{"token":"t","answer":"a","x":1}`, 400, 0},
		{"oversize body", "/booths/1/answers", `{"token":"` + strings.Repeat("a", int(MaxBodyBytes)) + `","answer":"a"}`, 400, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			limiter := &countingLimiter{}
			router := NewRouter(answerStore(), "", "", limiter)
			rec := postAnswerRequest(router, tt.path, testDeviceID, tt.body)
			assert.Equal(t, tt.status, rec.Code)
			assert.Equal(t, tt.calls, limiter.calls)
		})
	}
}

func TestPostAnswerRuneLimit(t *testing.T) {
	router := NewRouter(answerStore(), "", "", allowAll{})
	exact := strings.Repeat("é", 200)
	rec := postAnswerRequest(router, "/booths/1/answers", testDeviceID, answerBody(answerToken, exact))
	assert.Equal(t, http.StatusOK, rec.Code)
}

func TestPostAnswerDeviceID(t *testing.T) {
	limiter := &countingLimiter{}
	router := NewRouter(answerStore(), "", "", limiter)
	for _, device := range []string{"", "not-a-uuid"} {
		rec := postAnswerRequest(router, "/booths/1/answers", device, answerBody(answerToken, "x"))
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	}
	assert.Zero(t, limiter.calls)
}

func TestPostAnswerStoreError(t *testing.T) {
	store := fakeStore{get: func(context.Context, int64) (Booth, error) { return Booth{}, assert.AnError }}
	rec := postAnswerRequest(NewRouter(store, "", "", allowAll{}), "/booths/1/answers", testDeviceID, answerBody(answerToken, "x"))
	require.Equal(t, http.StatusInternalServerError, rec.Code)
	assert.NotContains(t, rec.Body.String(), assert.AnError.Error())
}
