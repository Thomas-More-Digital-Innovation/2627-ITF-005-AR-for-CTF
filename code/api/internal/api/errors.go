package api

import (
	"encoding/json"
	"net/http"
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

// Status returns the HTTP status for a known code, or 500 for an unknown code.
func (c ErrorCode) Status() int {
	switch c {
	case InvalidRequest:
		return http.StatusBadRequest
	case Unauthorized:
		return http.StatusUnauthorized
	case NotFound:
		return http.StatusNotFound
	case RateLimited:
		return http.StatusTooManyRequests
	default:
		return http.StatusInternalServerError
	}
}

// WriteError writes a safe JSON error response.
func WriteError(w http.ResponseWriter, code ErrorCode) {
	message := map[ErrorCode]string{
		InvalidRequest: "Invalid request.",
		Unauthorized:   "Unauthorized.",
		NotFound:       "Not found.",
		RateLimited:    "Too many attempts, try again later.",
		Internal:       "Internal server error.",
	}
	if _, ok := message[code]; !ok {
		code = Internal
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code.Status())
	_ = json.NewEncoder(w).Encode(ErrorBody{Error: code, Message: message[code]})
}
