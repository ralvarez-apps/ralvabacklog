package backlog

import (
	"crypto/rand"
	"errors"
	"fmt"
	"regexp"
	"strings"
)

// The id is a random 6-character prefix in Crockford base32, lowercase.
// 256 is a multiple of 32, so mapping one random byte to one symbol is unbiased.
const (
	idAlphabet = "0123456789abcdefghjkmnpqrstvwxyz"
	idLength   = 6
	maxSlugLen = 60
)

var (
	idPattern         = regexp.MustCompile(`^[0-9a-hjkmnp-tv-z]{6}$`)
	fileNamePattern   = regexp.MustCompile(`^([0-9a-hjkmnp-tv-z]{6})-([a-z0-9]+(?:-[a-z0-9]+)*)\.md$`)
	projectRefPattern = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*#[0-9a-hjkmnp-tv-z]{6}$`)
	slugPattern       = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)
	nonSlugRun        = regexp.MustCompile(`[^a-z0-9]+`)
)

// newID returns a random id from crypto/rand.
func newID() (string, error) {
	buf := make([]byte, idLength)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	for i, b := range buf {
		buf[i] = idAlphabet[int(b)%len(idAlphabet)]
	}
	return string(buf), nil
}

// slugify turns a title into a file-name slug. Any run of characters outside
// [a-z0-9] becomes one dash, so accented letters also act as separators.
func slugify(title string) string {
	s := strings.Trim(nonSlugRun.ReplaceAllString(strings.ToLower(title), "-"), "-")
	if len(s) > maxSlugLen {
		s = strings.Trim(s[:maxSlugLen], "-")
	}
	if s == "" {
		return "item"
	}
	return s
}

// validRef reports whether ref is a local id or a project#id reference.
func validRef(ref string) bool {
	return idPattern.MatchString(ref) || projectRefPattern.MatchString(ref)
}

// isLocalRef reports whether ref points into the same project.
func isLocalRef(ref string) bool {
	return !strings.Contains(ref, "#")
}

// ParseRef parses "<id>" or "<project>#<id>".
func ParseRef(s string) (Ref, error) {
	project, id, qualified := strings.Cut(s, "#")
	if !qualified {
		if s == "" {
			return Ref{}, errors.New("an item reference is required")
		}
		return Ref{ID: s}, nil
	}
	if project == "" || id == "" {
		return Ref{}, fmt.Errorf("reference %q must be <project>#<id>", s)
	}
	return Ref{Project: project, ID: id}, nil
}
