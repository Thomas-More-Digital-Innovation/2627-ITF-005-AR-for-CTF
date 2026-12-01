package api

import (
	"encoding/json"
	"math"
	"net/http"
	"strconv"
	"time"
)

// ErrorCode is a stable machine-readable API error.
type ErrorCode string

const (
	// InvalidRequest reports malformed or invalid request data.
	InvalidRequest ErrorCode = "invalid_request"
	// Unauthorized reports missing or incorrect admin credentials.
	Unauthorized ErrorCode = "unauthorized"
	// NotFound reports a missing booth or mismatched scan token.
	NotFound ErrorCode = "not_found"
	// RateLimited reports an exceeded answer attempt limit.
	RateLimited ErrorCode = "rate_limited"
	// Internal reports a server failure without exposing details.
	Internal ErrorCode = "internal"
)

// ErrorBody is the common body for API errors.
type ErrorBody struct {
	Error   ErrorCode `json:"error"`
	Message string    `json:"message"`
}

type errorInfo struct {
	status  int
	message string
}

var errorInfos = map[ErrorCode]errorInfo{
	InvalidRequest: {http.StatusBadRequest, "Invalid request."},
	Unauthorized:   {http.StatusUnauthorized, "Unauthorized."},
	NotFound:       {http.StatusNotFound, "Not found."},
	RateLimited:    {http.StatusTooManyRequests, "Too many attempts, try again later."},
	Internal:       {http.StatusInternalServerError, "Internal server error."},
}

// WriteError writes a safe JSON error response. An unknown code is written as
// Internal. Use WriteRateLimited for RateLimited, which also needs Retry-After.
func WriteError(w http.ResponseWriter, code ErrorCode) {
	info, ok := errorInfos[code]
	if !ok {
		code, info = Internal, errorInfos[Internal]
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(info.status)
	_ = json.NewEncoder(w).Encode(ErrorBody{Error: code, Message: info.message})
}

// WriteRateLimited writes a 429 with Retry-After in whole seconds, rounded up
// and at least 1.
func WriteRateLimited(w http.ResponseWriter, retryAfter time.Duration) {
	seconds := max(1, int(math.Ceil(retryAfter.Seconds())))
	w.Header().Set("Retry-After", strconv.Itoa(seconds))
	WriteError(w, RateLimited)
}
