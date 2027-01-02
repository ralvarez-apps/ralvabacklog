package backlog

import (
	"errors"
	"strings"
	"testing"
)

func TestSplitFrontmatter(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name, doc, wantFM, wantBody string
		wantErr                     bool
	}{
		{"with body", "---\ntitle: a\n---\nbody\n", "title: a\n", "body\n", false},
		{"empty body", "---\ntitle: a\n---", "title: a\n", "", false},
		{"empty frontmatter", "---\n---\nbody", "", "body", false},
		{"missing opening", "title: a\n", "", "", true},
		{"missing closing", "---\ntitle: a\n", "", "", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			fm, body, err := splitFrontmatter(tc.doc)
			if (err != nil) != tc.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tc.wantErr)
			}
			if err != nil {
				return
			}
			if fm != tc.wantFM || body != tc.wantBody {
				t.Fatalf("got (%q, %q), want (%q, %q)", fm, body, tc.wantFM, tc.wantBody)
			}
		})
	}
}

func TestDecodeItemRejectsForbiddenKeys(t *testing.T) {
	t.Parallel()
	for _, src := range []string{
		"title: a\npriority: p2\nsection: api\nstatus: pending\n",
		"title: a\npriority: p2\nsection: api\ncreated_at: 2026-11-01\n",
	} {
		if _, err := decodeItem(src); err == nil {
			t.Fatalf("decodeItem(%q) accepted a forbidden key", src)
		}
	}
}

func TestItemFrontmatterValidate(t *testing.T) {
	t.Parallel()
	valid := itemFrontmatter{Title: "t", Priority: P2, Section: "api"}
	cases := []struct {
		name    string
		mutate  func(*itemFrontmatter)
		wantErr bool
	}{
		{"valid", func(*itemFrontmatter) {}, false},
		{"missing title", func(fm *itemFrontmatter) { fm.Title = " " }, true},
		{"bad priority", func(fm *itemFrontmatter) { fm.Priority = "p9" }, true},
		{"missing section", func(fm *itemFrontmatter) { fm.Section = "" }, true},
		{"local blocker", func(fm *itemFrontmatter) { fm.BlockedBy = []string{"k7f3qz"} }, false},
		{"project blocker", func(fm *itemFrontmatter) { fm.BlockedBy = []string{"ralvadeck#m4x9pa"} }, false},
		{"id with forbidden letter", func(fm *itemFrontmatter) { fm.BlockedBy = []string{"k7i3qz"} }, true},
		{"related without project", func(fm *itemFrontmatter) { fm.Related = []string{"k7f3qz"} }, true},
		{"resolution dropped", func(fm *itemFrontmatter) { fm.Resolution = "dropped" }, false},
		{"resolution other", func(fm *itemFrontmatter) { fm.Resolution = "archived" }, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			fm := valid
			tc.mutate(&fm)
			if err := fm.validate(); (err != nil) != tc.wantErr {
				t.Fatalf("validate() = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}

func TestRenderItemRoundTrip(t *testing.T) {
	t.Parallel()
	fm := itemFrontmatter{
		Title:     "Export backlog: JSON",
		Priority:  P1,
		Section:   "api",
		Topics:    []string{"export", "cli"},
		BlockedBy: []string{"k7f3qz", "ralvadeck#m4x9pa"},
	}
	doc, err := renderItem(fm, "Body text\n")
	if err != nil {
		t.Fatal(err)
	}
	src, body, err := splitFrontmatter(doc)
	if err != nil {
		t.Fatal(err)
	}
	got, err := decodeItem(src)
	if err != nil {
		t.Fatal(err)
	}
	if body != "Body text\n" || got.Title != fm.Title || got.Priority != fm.Priority ||
		!strings.Contains(src, "blocked_by") {
		t.Fatalf("round trip lost data: body=%q got=%+v", body, got)
	}
	if got.Resolution != "" || len(got.Related) != 0 {
		t.Fatalf("optional empty fields were written: %+v", got)
	}
}

func TestProjectFrontmatterValidate(t *testing.T) {
	t.Parallel()
	ok := projectFrontmatter{Slug: "ralvadeck", Name: "Ralvadeck", Sections: []string{"api", "ui"}}
	if err := ok.validate(); err != nil {
		t.Fatalf("valid project rejected: %v", err)
	}
	bad := []projectFrontmatter{
		{Slug: "Ralva Deck", Name: "x", Sections: []string{"api"}},
		{Slug: "x", Name: "", Sections: []string{"api"}},
		{Slug: "x", Name: "x", Sections: nil},
		{Slug: "x", Name: "x", Sections: []string{"api", "api"}},
	}
	for _, pf := range bad {
		if err := pf.validate(); err == nil {
			t.Fatalf("validate(%+v) accepted an invalid project", pf)
		}
	}
}

func TestDecodeStrictEmptyDocument(t *testing.T) {
	t.Parallel()
	var fm itemFrontmatter
	if err := decodeStrict("", &fm); err != nil {
		t.Fatalf("empty document should decode to zero value, got %v", err)
	}
	if err := decodeStrict("title: [", &fm); err == nil || errors.Is(err, ErrRootNotFound) {
		t.Fatalf("broken YAML should fail, got %v", err)
	}
}

func TestValidatePriority(t *testing.T) {
	t.Parallel()
	for _, p := range []Priority{P0, P1, P2, P3} {
		if err := ValidatePriority(p); err != nil {
			t.Errorf("ValidatePriority(%q) unexpected err: %v", p, err)
		}
	}
	for _, bad := range []Priority{"", "p4", "P1"} {
		err := ValidatePriority(bad)
		want := `priority "` + string(bad) + `" must be p0, p1, p2 or p3`
		if err == nil || err.Error() != want {
			t.Errorf("ValidatePriority(%q) err = %v, want %q", bad, err, want)
		}
	}
}
