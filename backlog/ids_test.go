package backlog

import (
	"regexp"
	"strings"
	"testing"
)

func TestIDAlphabet(t *testing.T) {
	t.Parallel()
	oneChar := regexp.MustCompile(`^[0-9a-hjkmnp-tv-z]$`)
	if len(idAlphabet) != 32 {
		t.Fatalf("alphabet has %d symbols, want 32", len(idAlphabet))
	}
	for _, c := range idAlphabet {
		if !oneChar.MatchString(string(c)) {
			t.Fatalf("alphabet symbol %q is outside the ADR-0003 class", c)
		}
	}
	for _, banned := range "ilou" {
		if strings.ContainsRune(idAlphabet, banned) {
			t.Fatalf("alphabet contains banned letter %q", banned)
		}
	}
}

func TestNewIDShape(t *testing.T) {
	t.Parallel()
	seen := make(map[string]bool)
	for range 200 {
		id, err := newID()
		if err != nil {
			t.Fatal(err)
		}
		if !idPattern.MatchString(id) {
			t.Fatalf("newID() = %q does not match the id pattern", id)
		}
		seen[id] = true
	}
	if len(seen) < 199 {
		t.Fatalf("200 ids produced only %d distinct values", len(seen))
	}
}

func TestSlugify(t *testing.T) {
	t.Parallel()
	cases := map[string]string{
		"Export backlog to JSON": "export-backlog-to-json",
		"  ¡Hola!!  ":            "hola",
		"":                       "item",
		"!!!":                    "item",
	}
	for in, want := range cases {
		if got := slugify(in); got != want {
			t.Errorf("slugify(%q) = %q, want %q", in, got, want)
		}
	}
	long := slugify(strings.Repeat("word ", 40))
	if len(long) > maxSlugLen || strings.HasSuffix(long, "-") {
		t.Fatalf("long slug %q is not capped or ends with a dash", long)
	}
	if !slugPattern.MatchString(long) {
		t.Fatalf("long slug %q is not valid kebab-case", long)
	}
}

func TestFileNamePattern(t *testing.T) {
	t.Parallel()
	valid := []string{"k7f3qz-export-backlog.md", "aaaaaa-a.md"}
	invalid := []string{"007-export.md", "k7i3qz-x.md", "k7f3qz-X.md", "k7f3qz-x.txt", "k7f3qz.md"}
	for _, name := range valid {
		if !fileNamePattern.MatchString(name) {
			t.Errorf("%q should be a valid item file name", name)
		}
	}
	for _, name := range invalid {
		if fileNamePattern.MatchString(name) {
			t.Errorf("%q should be rejected", name)
		}
	}
}
