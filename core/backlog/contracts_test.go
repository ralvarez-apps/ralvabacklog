package backlog

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The examples in contracts/yaml are the shared fixtures: the Go decoder must
// agree with the JSON Schemas on every one of them. valid-* must pass, invalid-* must fail.
const contractExamples = "../../contracts/yaml/examples"

func TestItemContractExamples(t *testing.T) {
	t.Parallel()
	files, err := filepath.Glob(filepath.Join(contractExamples, "item", "*.yaml"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no item examples found: %v", err)
	}
	for _, path := range files {
		name := filepath.Base(path)
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			fm, err := decodeItem(string(data))
			if err == nil {
				err = fm.validate()
			}
			wantValid := strings.HasPrefix(name, "valid-")
			if (err == nil) != wantValid {
				t.Fatalf("valid = %v, want %v (err: %v)", err == nil, wantValid, err)
			}
		})
	}
}

func TestProjectContractExamples(t *testing.T) {
	t.Parallel()
	files, err := filepath.Glob(filepath.Join(contractExamples, "project", "*.yaml"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no project examples found: %v", err)
	}
	for _, path := range files {
		name := filepath.Base(path)
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			var pf projectFrontmatter
			err = decodeStrict(string(data), &pf)
			if err == nil {
				err = pf.validate()
			}
			wantValid := name == "valid.yaml"
			if (err == nil) != wantValid {
				t.Fatalf("valid = %v, want %v (err: %v)", err == nil, wantValid, err)
			}
		})
	}
}
