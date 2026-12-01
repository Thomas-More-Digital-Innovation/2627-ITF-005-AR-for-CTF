package api

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
)

// NewToken creates a 128-bit random scan token without base64 padding.
func NewToken() (string, error) {
	var raw [16]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(raw[:]), nil
}

// Payload returns the exact QR content for a scan token.
func Payload(token string) string {
	return "arctf://b/" + token
}

// TokenEqual compares two scan tokens in constant time.
func TokenEqual(a, b string) bool {
	return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}
