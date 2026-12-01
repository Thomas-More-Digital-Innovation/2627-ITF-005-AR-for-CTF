package api

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"regexp"
)

// DeviceIDHeader names the anonymous participant identifier header.
const DeviceIDHeader = "X-Device-ID"

// MaxBodyBytes is the largest accepted JSON request body.
const MaxBodyBytes int64 = 16 * 1024

var deviceIDPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

// ValidDeviceID reports whether id is a canonical hyphenated UUID.
func ValidDeviceID(id string) bool {
	return deviceIDPattern.MatchString(id)
}

// DecodeJSON reads one JSON value, rejecting unknown fields and trailing data.
// Callers limit the body size with MaxBodyBytes.
func DecodeJSON(r io.Reader, dst any) error {
	decoder := json.NewDecoder(r)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(dst); err != nil {
		return fmt.Errorf("%w: %v", ErrInvalid, err)
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		return fmt.Errorf("%w: trailing JSON data", ErrInvalid)
	}
	return nil
}

// ETag returns the quoted SHA-256 hash of a response body.
func ETag(body []byte) string {
	sum := sha256.Sum256(body)
	return `"` + hex.EncodeToString(sum[:]) + `"`
}
