package api

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestValidDeviceID(t *testing.T) {
	for _, tt := range []struct {
		id string
		ok bool
	}{
		{"12345678-1234-1234-1234-123456789abc", true},
		{"ABCDEF12-ABCD-EF12-ABCD-ABCDEF123456", true},
		{"12345678123412341234123456789abc", false},
		{"12345678-1234-1234-1234-123456789ab", false},
		{"12345678-1234-1234-1234-123456789abg", false},
		{" 12345678-1234-1234-1234-123456789abc", false},
		{"", false},
	} {
		t.Run(tt.id, func(t *testing.T) {
			assert.Equal(t, tt.ok, ValidDeviceID(tt.id))
		})
	}
}

func TestDecodeJSON(t *testing.T) {
	for _, tt := range []struct {
		name, body string
		ok         bool
	}{
		{"valid", `{"answer":"yes"}`, true},
		{"empty body", "", false},
		{"malformed", `{"answer":`, false},
		{"unknown field", `{"other":1}`, false},
		{"trailing object", `{} {}`, false},
		{"trailing text", `{} x`, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var dst struct {
				Answer string `json:"answer"`
			}
			err := DecodeJSON(strings.NewReader(tt.body), &dst)
			if tt.ok {
				assert.NoError(t, err)
				return
			}
			assert.ErrorIs(t, err, ErrInvalid)
		})
	}
}

func TestETag(t *testing.T) {
	const abc = `"ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad"`
	assert.Equal(t, abc, ETag([]byte("abc")))
	assert.Len(t, ETag(nil), 66)
	assert.Equal(t, ETag([]byte("abc")), ETag([]byte("abc")))
	assert.NotEqual(t, ETag([]byte("abc")), ETag([]byte("abd")))
}
