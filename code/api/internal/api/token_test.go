package api

import (
	"encoding/base64"
	"testing"
)

func TestNewToken(t *testing.T) {
	first, err := NewToken()
	if err != nil {
		t.Fatal(err)
	}
	second, err := NewToken()
	if err != nil {
		t.Fatal(err)
	}
	for _, token := range []string{first, second} {
		raw, err := base64.RawURLEncoding.DecodeString(token)
		if err != nil || len(raw) != 16 || len(token) != 22 {
			t.Fatalf("invalid scan token %q: %v", token, err)
		}
	}
	if first == second {
		t.Fatal("random tokens repeated")
	}
}

func TestHashTokenAndPayload(t *testing.T) {
	const token = "abc"
	if got := HashToken(token); got != "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad" {
		t.Fatalf("HashToken = %q", got)
	}
	if got := Payload(token); got != "arctf://b/abc" {
		t.Fatalf("Payload = %q", got)
	}
}

func TestTokenEqual(t *testing.T) {
	for _, tt := range []struct {
		a, b string
		want bool
	}{
		{"same", "same", true},
		{"same", "diff", false},
		{"same", "short", false},
		{"", "", true},
	} {
		if got := TokenEqual(tt.a, tt.b); got != tt.want {
			t.Fatalf("TokenEqual(%q, %q) = %v", tt.a, tt.b, got)
		}
	}
}
