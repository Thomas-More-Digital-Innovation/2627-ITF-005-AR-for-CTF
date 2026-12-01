package api

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"net/http"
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

// DecodeJSON reads one JSON value, rejecting oversized bodies and unknown fields.
func DecodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/json" {
		return fmt.Errorf("%w: Content-Type must be application/json", ErrInvalid)
	}
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, MaxBodyBytes))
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
