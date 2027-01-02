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
			t.Fatalf("alphabet symbol %q is outside the id alphabet", c)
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

func TestParseRef(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name    string
		in      string
		want    Ref
		wantErr string
	}{
		{name: "local", in: "k7f3qz", want: Ref{ID: "k7f3qz"}},
		{name: "qualified", in: "ralvadeck#m4x9pa", want: Ref{Project: "ralvadeck", ID: "m4x9pa"}},
		{name: "empty", in: "", wantErr: "an item reference is required"},
		{name: "missing project", in: "#aaaaaa", wantErr: `reference "#aaaaaa" must be <project>#<id>`},
		{name: "missing id", in: "proj#", wantErr: `reference "proj#" must be <project>#<id>`},
		{name: "hash only", in: "#", wantErr: `reference "#" must be <project>#<id>`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, err := ParseRef(tc.in)
			if tc.wantErr != "" {
				if err == nil || err.Error() != tc.wantErr {
					t.Fatalf("ParseRef(%q) err = %v, want %q", tc.in, err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("ParseRef(%q) unexpected err: %v", tc.in, err)
			}
			if got != tc.want {
				t.Fatalf("ParseRef(%q) = %+v, want %+v", tc.in, got, tc.want)
			}
		})
	}
}
