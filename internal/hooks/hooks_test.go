package hooks_test

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"go.ralva.dev/ralvabacklog/internal/hooks"
)

func writeHooksFile(t *testing.T, path string, cfg hooks.ConfigFile) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestRunPreBlocksOnFailureAndAllowsOnZero(t *testing.T) {
	root := t.TempDir()
	global := filepath.Join(t.TempDir(), "hooks.json")

	writeHooksFile(t, global, hooks.ConfigFile{
		SchemaVersion: hooks.SchemaVersion,
		Hooks: []hooks.Spec{
			{Name: "block", Phase: hooks.PhasePre, Ops: []string{"done"}, Command: []string{"sh", "-c", "exit 3"}},
		},
	})
	var stderr bytes.Buffer
	runner := &hooks.Runner{GlobalPath: global, Stdout: &stderr, Stderr: &stderr}

	err := runner.RunPre(
		context.Background(),
		hooks.Input{Op: "done", Actor: hooks.ActorCLI, Root: root, ItemIDs: []string{"k7f3qz"}},
	)
	if err == nil || !strings.Contains(err.Error(), "block") {
		t.Fatalf("expected pre-hook block error, got %v", err)
	}

	// Non-matching op succeeds without running hook.
	if err := runner.RunPre(
		context.Background(),
		hooks.Input{Op: "add", Actor: hooks.ActorCLI, Root: root},
	); err != nil {
		t.Fatalf("non-matching op failed: %v", err)
	}

	// RBG_NO_HOOKS=1 bypasses pre-hook.
	t.Setenv(hooks.EnvNoHooks, "1")
	if err := runner.RunPre(
		context.Background(),
		hooks.Input{Op: "done", Actor: hooks.ActorCLI, Root: root},
	); err != nil {
		t.Fatalf("RBG_NO_HOOKS=1 did not bypass pre-hook: %v", err)
	}
}

func TestRunPostNeverFailsAndPassesCleanEnvelope(t *testing.T) {
	t.Setenv("MY_SECRET_TOKEN", "top-secret-value")
	root := t.TempDir()
	global := filepath.Join(t.TempDir(), "hooks.json")
	dumpPath := filepath.Join(t.TempDir(), "stdin.json")
	envPath := filepath.Join(t.TempDir(), "env.txt")

	writeHooksFile(t, global, hooks.ConfigFile{
		SchemaVersion: hooks.SchemaVersion,
		Hooks: []hooks.Spec{
			{
				Name:  "capture",
				Phase: hooks.PhasePost,
				Command: []string{
					"sh", "-c",
					`cat > "$1"; env > "$2"; echo "noisy-stdout"; exit 9`,
					"sh", dumpPath, envPath,
				},
			},
		},
	})
	var stdout, stderr bytes.Buffer
	runner := &hooks.Runner{GlobalPath: global, Stdout: &stdout, Stderr: &stderr}
	runner.RunPost(context.Background(), hooks.Input{
		Op:        "done",
		Actor:     hooks.ActorMCP,
		Root:      root,
		ItemIDs:   []string{"k7f3qz"},
		Changes:   []hooks.Change{{ID: "k7f3qz", Title: "Ship hooks"}},
		Committed: true,
	})

	// MCP actor redirects hook stdout away from caller stdout.
	if stdout.Len() != 0 {
		t.Fatalf("expected isolated MCP stdout, got %q", stdout.String())
	}
	if !strings.Contains(stderr.String(), "warning: post-hook \"capture\" failed") {
		t.Fatalf("expected warning in stderr, got %q", stderr.String())
	}

	rawEnv, err := os.ReadFile(envPath)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(rawEnv), "top-secret-value") {
		t.Fatalf("hook inherited unrelated secret env var")
	}

	rawJSON, err := os.ReadFile(dumpPath)
	if err != nil {
		t.Fatal(err)
	}
	var env hooks.Envelope
	if err := json.Unmarshal(rawJSON, &env); err != nil {
		t.Fatalf("decode envelope: %v", err)
	}
	if env.SchemaVersion != 1 || env.HookPhase != hooks.PhasePost || env.Op != "done" || env.Actor != hooks.ActorMCP ||
		!env.Committed {
		t.Fatalf("unexpected envelope: %+v", env)
	}
	if len(env.EventID) != 36 || env.EventID[14] != '7' {
		t.Fatalf("expected UUIDv7 event_id, got %q", env.EventID)
	}
}

func TestRunPreTimeout(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	global := filepath.Join(t.TempDir(), "hooks.json")
	writeHooksFile(t, global, hooks.ConfigFile{
		SchemaVersion: hooks.SchemaVersion,
		Hooks: []hooks.Spec{
			{Name: "slow", Phase: hooks.PhasePre, TimeoutSeconds: 1, Command: []string{"sleep", "5"}},
		},
	})
	var buf bytes.Buffer
	runner := &hooks.Runner{GlobalPath: global, Stdout: &buf, Stderr: &buf}
	err := runner.RunPre(context.Background(), hooks.Input{Op: "add", Actor: hooks.ActorCLI, Root: root})
	if err == nil || !strings.Contains(err.Error(), "timed out") {
		t.Fatalf("expected timeout error, got %v", err)
	}
}
