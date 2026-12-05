package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Thomas-More-Digital-Innovation/2627-ITF-005-AR-for-CTF/code/api/internal/api"
	"github.com/Thomas-More-Digital-Innovation/2627-ITF-005-AR-for-CTF/code/api/internal/config"
	"github.com/Thomas-More-Digital-Innovation/2627-ITF-005-AR-for-CTF/code/api/internal/testdb"
)

const (
	adminSecret  = "integration-admin-secret-0123456789abcdef"
	overrideCode = "staff-override-code"
	payloadStart = "arctf://b/"
)

type response struct {
	status int
	header http.Header
	body   []byte
}

type testAPI struct {
	t   *testing.T
	url string
}

// startAPI builds the API through config.Load and newHandler, like main does,
// on an isolated schema, and serves it over HTTP.
func startAPI(t *testing.T) testAPI {
	t.Helper()
	databaseURL, _ := testdb.URL(t)
	env := map[string]string{
		"DATABASE_URL":        databaseURL,
		"ADMIN_SECRET":        adminSecret,
		"STAFF_OVERRIDE_CODE": overrideCode,
	}
	cfg, err := config.Load(func(key string) string { return env[key] })
	require.NoError(t, err)
	handler, closePool, err := newHandler(context.Background(), cfg)
	require.NoError(t, err)
	t.Cleanup(closePool)
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	return testAPI{t: t, url: server.URL}
}

func (a testAPI) do(method, path string, header map[string]string, body any) response {
	a.t.Helper()
	var reader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		require.NoError(a.t, err)
		reader = bytes.NewReader(raw)
	}
	req, err := http.NewRequestWithContext(context.Background(), method, a.url+path, reader)
	require.NoError(a.t, err)
	for key, value := range header {
		req.Header.Set(key, value)
	}
	resp, err := http.DefaultClient.Do(req)
	require.NoError(a.t, err)
	defer func() { require.NoError(a.t, resp.Body.Close()) }()
	raw, err := io.ReadAll(resp.Body)
	require.NoError(a.t, err)
	return response{status: resp.StatusCode, header: resp.Header, body: raw}
}

// newDeviceID returns a random UUID so every call gets its own rate limit budget.
func newDeviceID(t *testing.T) string {
	t.Helper()
	var raw [16]byte
	_, err := rand.Read(raw[:])
	require.NoError(t, err)
	return fmt.Sprintf("%x-%x-%x-%x-%x", raw[0:4], raw[4:6], raw[6:8], raw[8:10], raw[10:])
}

func decode[T any](t *testing.T, resp response) T {
	t.Helper()
	var value T
	require.NoError(t, json.Unmarshal(resp.body, &value), string(resp.body))
	return value
}

func (a testAPI) admin(method, path string, body any) response {
	a.t.Helper()
	return a.do(method, path, map[string]string{"Authorization": "Bearer " + adminSecret}, body)
}

func (a testAPI) participant(deviceID, path string, extra map[string]string) response {
	a.t.Helper()
	header := map[string]string{api.DeviceIDHeader: deviceID}
	for key, value := range extra {
		header[key] = value
	}
	return a.do(http.MethodGet, path, header, nil)
}

func (a testAPI) answer(deviceID string, boothID int64, token, text string) response {
	a.t.Helper()
	return a.do(http.MethodPost, "/booths/"+strconv.FormatInt(boothID, 10)+"/answers",
		map[string]string{api.DeviceIDHeader: deviceID}, api.AnswerRequest{Token: token, Answer: text})
}

func (a testAPI) requireFlag(boothID int64, token, text, flag string) {
	a.t.Helper()
	resp := a.answer(newDeviceID(a.t), boothID, token, text)
	require.Equal(a.t, http.StatusOK, resp.status, string(resp.body))
	assert.Equal(a.t, api.AnswerResponse{Correct: true, Flag: flag}, decode[api.AnswerResponse](a.t, resp), text)
}

func (a testAPI) createBooth(in api.BoothInput) (api.AdminBooth, string) {
	a.t.Helper()
	resp := a.admin(http.MethodPost, "/admin/booths", in)
	require.Equal(a.t, http.StatusCreated, resp.status, string(resp.body))
	booth := decode[api.AdminBooth](a.t, resp)
	require.True(a.t, strings.HasPrefix(booth.Payload, payloadStart), booth.Payload)
	return booth, strings.TrimPrefix(booth.Payload, payloadStart)
}

func requireErrorCode(t *testing.T, status int, code api.ErrorCode, resp response) {
	t.Helper()
	require.Equal(t, status, resp.status, string(resp.body))
	assert.Equal(t, code, decode[api.ErrorBody](t, resp).Error)
}

func TestIntegrationJourney(t *testing.T) {
	a := startAPI(t)
	first := api.BoothInput{
		Question: "Which protocol issues tickets?", AcceptedAnswers: []string{"Kerberos"},
		Flag: "CTF{booth_one}", Presentation: "flag",
	}
	second := api.BoothInput{
		Question: "Which tool scans ports?", AcceptedAnswers: []string{"nmap"},
		Flag: "CTF{booth_two}", Presentation: "marker",
	}
	var (
		booth1, booth2 api.AdminBooth
		token1, token2 string
		etag           string
	)

	t.Run("admin creates booths", func(t *testing.T) {
		booth1, token1 = a.createBooth(first)
		booth2, token2 = a.createBooth(second)
		assert.Less(t, booth1.ID, booth2.ID)
		assert.Equal(t, first.AcceptedAnswers, booth1.AcceptedAnswers)
		assert.NotEqual(t, token1, token2)
	})
	require.NotZero(t, booth2.ID)

	t.Run("participant lists booths without secrets", func(t *testing.T) {
		resp := a.participant(newDeviceID(t), "/booths", nil)
		require.Equal(t, http.StatusOK, resp.status, string(resp.body))
		etag = resp.header.Get("ETag")
		require.NotEmpty(t, etag)
		sum1, sum2 := sha256.Sum256([]byte(token1)), sha256.Sum256([]byte(token2))
		assert.Equal(t, []api.ParticipantBooth{
			{ID: booth1.ID, TokenHash: hex.EncodeToString(sum1[:]), Question: first.Question, Presentation: "flag"},
			{ID: booth2.ID, TokenHash: hex.EncodeToString(sum2[:]), Question: second.Question, Presentation: "marker"},
		}, decode[[]api.ParticipantBooth](t, resp))
		lower := strings.ToLower(string(resp.body))
		for _, secret := range []string{token1, token2, first.Flag, second.Flag, "kerberos", "nmap"} {
			assert.NotContains(t, lower, strings.ToLower(secret))
		}
	})

	t.Run("matching ETag is not modified", func(t *testing.T) {
		resp := a.participant(newDeviceID(t), "/booths", map[string]string{"If-None-Match": etag})
		assert.Equal(t, http.StatusNotModified, resp.status)
		assert.Empty(t, resp.body)
	})

	t.Run("admin edit changes the ETag", func(t *testing.T) {
		// why: acceptedAnswers is not in the participant list, so the question
		// changes too or the list body (and its ETag) would stay the same
		first.Question = "Which protocol issues tickets in Active Directory?"
		first.AcceptedAnswers = []string{"Kerberos", "krb5"}
		resp := a.admin(http.MethodPut, "/admin/booths/"+strconv.FormatInt(booth1.ID, 10), first)
		require.Equal(t, http.StatusOK, resp.status, string(resp.body))
		booth1 = decode[api.AdminBooth](t, resp)
		assert.Equal(t, payloadStart+token1, booth1.Payload)
		assert.Equal(t, first.AcceptedAnswers, booth1.AcceptedAnswers)
		list := a.participant(newDeviceID(t), "/booths", map[string]string{"If-None-Match": etag})
		require.Equal(t, http.StatusOK, list.status)
		assert.NotEqual(t, etag, list.header.Get("ETag"))
		assert.Equal(t, first.Question, decode[[]api.ParticipantBooth](t, list)[0].Question)
	})

	t.Run("answers", func(t *testing.T) {
		wrong := a.answer(newDeviceID(t), booth1.ID, token1, "nope")
		require.Equal(t, http.StatusOK, wrong.status)
		assert.JSONEq(t, `{"correct":false}`, string(wrong.body))
		a.requireFlag(booth1.ID, token1, "Kerberos", first.Flag)
		a.requireFlag(booth1.ID, token1, "  kérberos ", first.Flag)
		a.requireFlag(booth1.ID, token1, "kerberoz", first.Flag)
		a.requireFlag(booth1.ID, token1, "krb5", first.Flag)
		a.requireFlag(booth2.ID, token2, overrideCode, second.Flag)
		requireErrorCode(t, http.StatusNotFound, api.NotFound, a.answer(newDeviceID(t), booth1.ID, token2, "Kerberos"))
		adminAsAnswer := a.answer(newDeviceID(t), booth1.ID, token1, adminSecret)
		require.Equal(t, http.StatusOK, adminAsAnswer.status)
		assert.JSONEq(t, `{"correct":false}`, string(adminAsAnswer.body))
	})

	t.Run("fourth attempt is rate limited", func(t *testing.T) {
		device := newDeviceID(t)
		for range 3 {
			require.Equal(t, http.StatusOK, a.answer(device, booth1.ID, token1, "nope").status)
		}
		resp := a.answer(device, booth1.ID, token1, first.AcceptedAnswers[0])
		requireErrorCode(t, http.StatusTooManyRequests, api.RateLimited, resp)
		retryAfter, err := strconv.Atoi(resp.header.Get("Retry-After"))
		require.NoError(t, err)
		assert.GreaterOrEqual(t, retryAfter, 1)
	})

	t.Run("admin deletes a booth", func(t *testing.T) {
		resp := a.admin(http.MethodDelete, "/admin/booths/"+strconv.FormatInt(booth2.ID, 10), nil)
		require.Equal(t, http.StatusNoContent, resp.status, string(resp.body))
		requireErrorCode(t, http.StatusNotFound, api.NotFound, a.answer(newDeviceID(t), booth2.ID, token2, "nmap"))
		list := a.participant(newDeviceID(t), "/booths", nil)
		require.Equal(t, http.StatusOK, list.status)
		ids := []int64{}
		for _, booth := range decode[[]api.ParticipantBooth](t, list) {
			ids = append(ids, booth.ID)
		}
		assert.Equal(t, []int64{booth1.ID}, ids)
		adminList := a.admin(http.MethodGet, "/admin/booths", nil)
		require.Equal(t, http.StatusOK, adminList.status)
		assert.Equal(t, []api.AdminBooth{booth1}, decode[[]api.AdminBooth](t, adminList))
	})

	t.Run("access control", func(t *testing.T) {
		for name, header := range map[string]map[string]string{
			"no credentials":      nil,
			"override as bearer":  {"Authorization": "Bearer " + overrideCode},
			"basic instead of it": {"Authorization": "Basic " + adminSecret},
		} {
			resp := a.do(http.MethodGet, "/admin/booths", header, nil)
			requireErrorCode(t, http.StatusUnauthorized, api.Unauthorized, resp)
			assert.Equal(t, "Bearer", resp.header.Get("WWW-Authenticate"), name)
		}
		requireErrorCode(t, http.StatusBadRequest, api.InvalidRequest, a.do(http.MethodGet, "/booths", nil, nil))
	})
}
