package api

import (
	"errors"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestValidDeviceID(t *testing.T) {
	for _, tt := range []struct {
		id string
		ok bool
	}{
		{"12345678-1234-1234-1234-123456789abc", true},
		{"ABCDEF12-ABCD-EF12-ABCD-ABCDEF123456", true},
		{"12345678123412341234123456789abc", false},
		{"12345678-1234-1234-1234-123456789abg", false},
		{" 12345678-1234-1234-1234-123456789abc", false},
		{"", false},
	} {
		t.Run(tt.id, func(t *testing.T) {
			if got := ValidDeviceID(tt.id); got != tt.ok {
				t.Fatalf("ValidDeviceID(%q) = %v", tt.id, got)
			}
		})
	}
}

func TestDecodeJSON(t *testing.T) {
	for _, tt := range []struct {
		name, body, contentType string
		ok                      bool
	}{
		{"valid", `{"answer":"yes"}`, "application/json; charset=utf-8", true},
		{"missing body", "", "application/json", false},
		{"bad media type", `{}`, "text/plain", false},
		{"unknown field", `{"other":1}`, "application/json", false},
		{"trailing object", `{} {}`, "application/json", false},
		{"trailing text", `{} x`, "application/json", false},
		{"too large", `{"answer":"` + strings.Repeat("a", int(MaxBodyBytes)) + `"}`, "application/json", false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("POST", "/", strings.NewReader(tt.body))
			req.Header.Set("Content-Type", tt.contentType)
			var dst struct {
				Answer string `json:"answer"`
			}
			err := DecodeJSON(httptest.NewRecorder(), req, &dst)
			if (err == nil) != tt.ok || (err != nil && !errors.Is(err, ErrInvalid)) {
				t.Fatalf("DecodeJSON() = %v, want valid=%v", err, tt.ok)
			}
		})
	}
}

func TestETag(t *testing.T) {
	const want = `"ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad"`
	if got := ETag([]byte("abc")); got != want {
		t.Fatalf("ETag = %q, want %q", got, want)
	}
}
