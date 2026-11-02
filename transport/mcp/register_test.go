package mcp

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func readJSON(t *testing.T, path string) map[string]any {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	var v map[string]any
	if err = json.Unmarshal(data, &v); err != nil {
		t.Fatalf("%s is not JSON: %v", path, err)
	}
	return v
}

func TestInstallBothFiles(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()

	paths, err := Install(InstallOptions{Dir: dir, ReadOnly: true, Tools: ToolAll})
	if err != nil {
		t.Fatalf("Install: %v", err)
	}
	if len(paths) != 2 {
		t.Fatalf("paths: got %d want 2", len(paths))
	}

	claude := readJSON(t, filepath.Join(dir, claudeFile))
	servers := claude[claudeKey].(map[string]any)
	entry := servers["rdk"].(map[string]any)
	if entry["command"] != "rdk" {
		t.Errorf("claude command: %v", entry["command"])
	}
	args := entry["args"].([]any)
	if len(args) != 2 || args[0] != "mcp" || args[1] != "--read-only" {
		t.Errorf("claude args: %v", args)
	}

	oc := readJSON(t, filepath.Join(dir, openCodeFile))
	ocServers := oc[openCodeKey].(map[string]any)
	ocEntry := ocServers["rdk"].(map[string]any)
	if ocEntry["type"] != "local" || ocEntry["enabled"] != true {
		t.Errorf("opencode entry: %v", ocEntry)
	}
	cmd := ocEntry["command"].([]any)
	if len(cmd) != 3 || cmd[0] != "rdk" || cmd[1] != "mcp" || cmd[2] != "--read-only" {
		t.Errorf("opencode command: %v", cmd)
	}
}

func TestInstallPreservesOtherServersAndKeys(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	existing := `{
  "mcp": {
    "rsk": {"command": ["rsk", "mcp"], "type": "local", "enabled": true}
  },
  "instructions": [".claude/skills/rsk-guide/SKILL.md"]
}`
	if err := os.WriteFile(filepath.Join(dir, openCodeFile), []byte(existing), 0o600); err != nil {
		t.Fatalf("seed: %v", err)
	}

	if _, err := Install(InstallOptions{Dir: dir, Tools: ToolOpenCode}); err != nil {
		t.Fatalf("Install: %v", err)
	}
	cfg := readJSON(t, filepath.Join(dir, openCodeFile))
	servers := cfg["mcp"].(map[string]any)
	if _, ok := servers["rsk"]; !ok {
		t.Error("the rsk server was dropped")
	}
	if _, ok := servers["rdk"]; !ok {
		t.Error("the rdk server was not written")
	}
	if _, ok := cfg["instructions"]; !ok {
		t.Error("an unrelated key was dropped")
	}
}

func TestInstallIsIdempotent(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	if _, err := Install(InstallOptions{Dir: dir, Tools: ToolAll}); err != nil {
		t.Fatalf("first Install: %v", err)
	}
	before, err := os.ReadFile(filepath.Join(dir, claudeFile))
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if _, err = Install(InstallOptions{Dir: dir, Tools: ToolAll}); err != nil {
		t.Fatalf("second Install: %v", err)
	}
	after, err := os.ReadFile(filepath.Join(dir, claudeFile))
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if string(before) != string(after) {
		t.Errorf("second install rewrote the file:\n%s\n%s", before, after)
	}
}

func TestInstallNamesTheServer(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	if _, err := Install(InstallOptions{Dir: dir, Name: "backlog", Tools: ToolClaude}); err != nil {
		t.Fatalf("Install: %v", err)
	}
	servers := readJSON(t, filepath.Join(dir, claudeFile))[claudeKey].(map[string]any)
	if _, ok := servers["backlog"]; !ok {
		t.Errorf("expected a 'backlog' entry, got %v", servers)
	}
}

func TestInstallRejectsUnknownTool(t *testing.T) {
	t.Parallel()
	if _, err := Install(InstallOptions{Dir: t.TempDir(), Tools: "vim"}); err == nil {
		t.Fatal("expected an error for an unknown tool")
	}
}
