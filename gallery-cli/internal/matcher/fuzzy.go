package matcher

import (
	"strings"
	"unicode"

	"github.com/agnivade/levenshtein"
)

// Normalize prepares a string for comparison by lowercasing and removing
// non-alphanumeric characters.
func Normalize(s string) string {
	s = strings.ToLower(s)
	var b strings.Builder
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// Match represents a fuzzy match result.
type Match struct {
	Title string
	Score float64 // 0.0 to 1.0, higher is better
}

// FuzzyMatch finds the best matching title from candidates.
// Returns the match and score. Score of 1.0 means exact match.
func FuzzyMatch(query string, candidates []string) Match {
	queryNorm := Normalize(query)
	if queryNorm == "" {
		return Match{}
	}

	var best Match

	for _, c := range candidates {
		cNorm := Normalize(c)
		if cNorm == "" {
			continue
		}

		// Exact match
		if queryNorm == cNorm {
			return Match{Title: c, Score: 1.0}
		}

		// Substring containment (high confidence)
		if strings.Contains(cNorm, queryNorm) || strings.Contains(queryNorm, cNorm) {
			score := 0.95 // High but not perfect
			if score > best.Score {
				best = Match{Title: c, Score: score}
			}
			continue
		}

		// Levenshtein distance
		dist := levenshtein.ComputeDistance(queryNorm, cNorm)
		maxLen := len(queryNorm)
		if len(cNorm) > maxLen {
			maxLen = len(cNorm)
		}
		if maxLen == 0 {
			continue
		}

		score := 1.0 - float64(dist)/float64(maxLen)
		if score > best.Score {
			best = Match{Title: c, Score: score}
		}
	}

	return best
}

// MatchesAboveThreshold returns true if the best match score exceeds threshold.
func MatchesAboveThreshold(query string, candidates []string, threshold float64) (Match, bool) {
	m := FuzzyMatch(query, candidates)
	return m, m.Score >= threshold
}
