package api

import (
	"net/http"
	"unicode/utf8"
)

// maxAnswerRunes is the longest accepted raw answer.
const maxAnswerRunes = 200

type answerRequest struct {
	Token  string `json:"token"`
	Answer string `json:"answer"`
}

type answerResponse struct {
	Correct bool   `json:"correct"`
	Flag    string `json:"flag,omitempty"`
}

// postAnswer checks an answer in the order fixed by SPEC-002: body, rate
// limit, booth, token, answer. Every failed lookup is the same 404 so a
// probe cannot tell an unknown booth from a wrong token.
func postAnswer(store Store, overrideCode string, limiter Limiter) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		req, ok := readAnswer(w, r)
		if !ok {
			return
		}
		if retryAfter, allowed := limiter.Allow(r.Header.Get(DeviceIDHeader)); !allowed {
			WriteRateLimited(w, retryAfter)
			return
		}
		id, ok := boothID(w, r)
		if !ok {
			return
		}
		booth, err := store.GetBooth(r.Context(), id)
		if writeStoreError(w, "get booth", err) {
			return
		}
		if !TokenEqual(booth.Token, req.Token) {
			WriteError(w, NotFound)
			return
		}
		if staffOverride(overrideCode, req.Answer) || answerMatches(req.Answer, booth.AcceptedAnswers) {
			writeJSON(w, http.StatusOK, answerResponse{Correct: true, Flag: booth.Flag})
			return
		}
		writeJSON(w, http.StatusOK, answerResponse{})
	}
}

func readAnswer(w http.ResponseWriter, r *http.Request) (answerRequest, bool) {
	var req answerRequest
	r.Body = http.MaxBytesReader(w, r.Body, MaxBodyBytes)
	if err := DecodeJSON(r.Body, &req); err != nil {
		WriteError(w, InvalidRequest)
		return answerRequest{}, false
	}
	answerLen := utf8.RuneCountInString(req.Answer)
	if req.Token == "" || answerLen < 1 || answerLen > maxAnswerRunes {
		WriteError(w, InvalidRequest)
		return answerRequest{}, false
	}
	return req, true
}
