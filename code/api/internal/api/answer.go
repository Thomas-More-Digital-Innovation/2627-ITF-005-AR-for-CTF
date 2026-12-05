package api

import (
	"crypto/sha256"
	"crypto/subtle"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

// shortAnswerRunes is the longest accepted answer that tolerates one typo.
const shortAnswerRunes = 8

// normalize trims, lowercases, collapses whitespace and strips diacritics.
func normalize(s string) string {
	decomposed := norm.NFD.String(strings.ToLower(s))
	stripped := strings.Map(func(r rune) rune {
		if unicode.Is(unicode.Mn, r) {
			return -1
		}
		return r
	}, decomposed)
	return norm.NFC.String(strings.Join(strings.Fields(stripped), " "))
}

// TODO: check if levenshtein is enough, otherwise hook a small LLM to check the answers
// levenshtein returns the edit distance between a and b, counted in runes.
func levenshtein(a, b string) int {
	ra, rb := []rune(a), []rune(b)
	prev := make([]int, len(rb)+1)
	cur := make([]int, len(rb)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(ra); i++ {
		cur[0] = i
		for j := 1; j <= len(rb); j++ {
			cost := 1
			if ra[i-1] == rb[j-1] {
				cost = 0
			}
			cur[j] = min(prev[j]+1, cur[j-1]+1, prev[j-1]+cost)
		}
		prev, cur = cur, prev
	}
	return prev[len(rb)]
}

// maxDistance is the typo tolerance for a normalized accepted answer. It
// uses the accepted answer's length so a short answer is not matched loosely.
func maxDistance(accepted string) int {
	if utf8.RuneCountInString(accepted) <= shortAnswerRunes {
		return 1
	}
	return 2
}

// answerMatches reports whether answer equals or nearly equals any accepted
// answer after normalization.
func answerMatches(answer string, accepted []string) bool {
	got := normalize(answer)
	if got == "" {
		return false
	}
	for _, candidate := range accepted {
		want := normalize(candidate)
		if want != "" && levenshtein(got, want) <= maxDistance(want) {
			return true
		}
	}
	return false
}

// staffOverride reports whether answer is the configured staff code. The
// comparison is exact: a fuzzy master code would unlock every booth on a typo.
func staffOverride(code, answer string) bool {
	if code == "" {
		return false
	}
	want, got := sha256.Sum256([]byte(code)), sha256.Sum256([]byte(answer))
	return subtle.ConstantTimeCompare(want[:], got[:]) == 1
}
