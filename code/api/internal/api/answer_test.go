package api

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNormalize(t *testing.T) {
	tests := []struct{ name, in, want string }{
		{"case", "Hello", "hello"},
		{"trim", "  hi\n", "hi"},
		{"whitespace runs", "a \t b\n\nc", "a b c"},
		{"diacritics", "Crème Brûlée", "creme brulee"},
		{"decomposed input", "é", "e"},
		{"only a combining mark", "́", ""},
		{"multi byte kept", "日本", "日本"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, normalize(tt.in))
		})
	}
}

func TestLevenshtein(t *testing.T) {
	tests := []struct {
		a, b string
		want int
	}{
		{"", "", 0}, {"abc", "abc", 0}, {"abc", "", 3}, {"", "abc", 3},
		{"kitten", "sitting", 3}, {"abc", "abd", 1}, {"abc", "ab", 1},
		{"日本語", "日本", 1}, {"é", "e", 1},
	}
	for _, tt := range tests {
		assert.Equal(t, tt.want, levenshtein(tt.a, tt.b), "%q %q", tt.a, tt.b)
	}
}

func TestAnswerMatches(t *testing.T) {
	tests := []struct {
		name     string
		answer   string
		accepted []string
		want     bool
	}{
		{"exact", "wireshark", []string{"wireshark"}, true},
		{"case and spacing", "  Wire  Shark ", []string{"wire shark"}, true},
		{"diacritics", "creme", []string{"Crème"}, true},
		{"8 runes, 1 error", "wireshaq", []string{"wireshar"}, true},
		{"8 runes, 2 errors", "wireshxx", []string{"wireshar"}, false},
		{"9 runes, 2 errors", "wiresharxx", []string{"wireshark"}, true},
		{"9 runes, 3 errors", "wiresharxxx", []string{"wireshark"}, false},
		{"short accepted, long submission", "sshhhhhhhhh", []string{"ssh"}, false},
		{"second accepted answer", "nmap", []string{"nessus", "nmap"}, true},
		{"wrong", "burp", []string{"nessus", "nmap"}, false},
		{"empty after normalize", "́ ", []string{"x", "́"}, false},
		{"no accepted answers", "x", nil, false},
		{"multi byte one error", "日本酒x", []string{"日本酒"}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, answerMatches(tt.answer, tt.accepted))
		})
	}
}

func TestStaffOverride(t *testing.T) {
	tests := []struct {
		name, code, answer string
		want               bool
	}{
		{"match", "s3cret", "s3cret", true},
		{"mismatch", "s3cret", "s3creT", false},
		{"no normalisation", "s3cret", " s3cret", false},
		{"disabled", "", "", false},
		{"disabled with answer", "", "anything", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, staffOverride(tt.code, tt.answer))
		})
	}
}
