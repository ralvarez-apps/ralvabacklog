// Package hooks executes generic, versioned pre- and post-mutation hooks for
// rbg CLI and local stdio MCP write operations. It has zero coupling to any
// downstream consumer or remote service.
package hooks

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

const (
	// SchemaVersion is the version of the JSON stdin envelope and hooks.json config.
	SchemaVersion = 1

	// PhasePre runs synchronously before writing to disk; non-zero exit aborts.
	PhasePre Phase = "pre"
	// PhasePost runs after writing (and optional commit); errors never fail rbg.
	PhasePost Phase = "post"

	// ActorCLI marks mutations triggered by the rbg CLI.
	ActorCLI Actor = "cli"
	// ActorMCP marks mutations triggered by the local stdio rbg MCP server.
	ActorMCP Actor = "mcp"

	// EnvNoHooks disables all hook execution when set to "1" or "true".
	EnvNoHooks = "RBG_NO_HOOKS"

	// DefaultTimeout bounds hook execution when a hook omits timeout_seconds.
	DefaultTimeout = 10 * time.Second

	globalSubdir = "rbg"
	repoSubdir   = ".rbg"
	hooksFile    = "hooks.json"

	hookEnvVars = 3

	uuidV7Bytes             = 16
	uuidVersionMask         = 0x0f
	uuidVersion7HighNibble  = 0x70
	uuidVariantRFC9562Mask  = 0x3f
	uuidVariantRFC9562Value = 0x80
)

type (
	// Phase identifies when a hook runs relative to the local disk write.
	Phase string

	// Actor identifies whether a CLI command or stdio MCP tool triggered the mutation.
	Actor string

	// ConfigFile is the strict schema of hooks.json (global or per-repo).
	ConfigFile struct {
		SchemaVersion int    `json:"schema_version"`
		Hooks         []Spec `json:"hooks"`
	}

	// Spec defines one registered hook command.
	Spec struct {
		Name           string   `json:"name"`
		Phase          Phase    `json:"phase"`
		Ops            []string `json:"ops,omitempty"`
		Command        []string `json:"command"`
		TimeoutSeconds int      `json:"timeout_seconds,omitempty"`
		// Source is populated at load time (global|repo) and never serialized back.
		Source string `json:"-"`
	}

	// ItemMeta carries allowed non-body item metadata for hook envelopes.
	ItemMeta struct {
		State      string   `json:"state,omitempty"`
		Priority   string   `json:"priority,omitempty"`
		Section    string   `json:"section,omitempty"`
		Resolution string   `json:"resolution,omitempty"`
		Topics     []string `json:"topics,omitempty"`
		BlockedBy  []string `json:"blocked_by,omitempty"`
		Related    []string `json:"related,omitempty"`
	}

	// Change records metadata for one item touched by a mutation (never its body).
	Change struct {
		ID     string    `json:"id"`
		Title  string    `json:"title,omitempty"`
		Before *ItemMeta `json:"before,omitempty"`
		After  *ItemMeta `json:"after,omitempty"`
	}

	// Envelope is the versioned JSON payload written to each hook's stdin.
	Envelope struct {
		SchemaVersion int       `json:"schema_version"`
		EventID       string    `json:"event_id"`
		HookPhase     Phase     `json:"hook_phase"`
		Op            string    `json:"op"`
		Actor         Actor     `json:"actor"`
		Root          string    `json:"root"`
		ItemIDs       []string  `json:"item_ids"`
		Changes       []Change  `json:"changes,omitempty"`
		Committed     bool      `json:"committed"`
		Branch        string    `json:"branch,omitempty"`
		HeadCommit    string    `json:"head_commit,omitempty"`
		BaseCommit    string    `json:"base_commit,omitempty"`
		Dirty         bool      `json:"dirty"`
		Timestamp     time.Time `json:"timestamp"`
	}

	// Input describes one mutation event passed to Runner.Run.
	Input struct {
		Op        string
		Actor     Actor
		Root      string
		ItemIDs   []string
		Changes   []Change
		Committed bool
	}

	// Runner loads hooks and executes them with bounded timeouts and safe stdio/env.
	Runner struct {
		GlobalPath string
		Stdout     io.Writer
		Stderr     io.Writer
	}
)

// Disabled reports whether hook execution is disabled by RBG_NO_HOOKS.
func Disabled() bool {
	val := strings.TrimSpace(strings.ToLower(os.Getenv(EnvNoHooks)))

	return val == "1" || val == "true"
}

// DefaultGlobalPath returns $XDG_CONFIG_HOME/rbg/hooks.json (or ~/.config/rbg/hooks.json).
func DefaultGlobalPath() (string, error) {
	if xdg := os.Getenv("XDG_CONFIG_HOME"); filepath.IsAbs(xdg) {
		return filepath.Join(xdg, globalSubdir, hooksFile), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("hooks: home dir: %w", err)
	}

	return filepath.Join(home, ".config", globalSubdir, hooksFile), nil
}

// RepoPath returns <worktreeRoot>/.rbg/hooks.json for a backlog root.
func RepoPath(root string) string {
	top := worktreeTop(root)

	return filepath.Join(top, repoSubdir, hooksFile)
}

// NewRunner returns a default Runner writing hook logs/errors to stderr.
func NewRunner(stderr io.Writer) *Runner {
	if stderr == nil {
		stderr = os.Stderr
	}

	return &Runner{
		Stdout: stderr,
		Stderr: stderr,
	}
}

// Load returns all configured hooks (global first, then repo) for root.
func (r *Runner) Load(root string) ([]Spec, error) {
	var all []Spec
	globalPath := r.GlobalPath
	if globalPath == "" {
		var err error
		globalPath, err = DefaultGlobalPath()
		if err != nil {
			globalPath = ""
		}
	}
	if globalPath != "" {
		specs, err := loadFile(globalPath, "global")
		if err != nil {
			return nil, err
		}
		all = append(all, specs...)
	}
	repoFile := RepoPath(root)
	specs, err := loadFile(repoFile, "repo")
	if err != nil {
		return nil, err
	}
	all = append(all, specs...)

	return all, nil
}

func loadFile(path, source string) ([]Spec, error) {
	raw, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("hooks: read %s: %w", path, err)
	}

	var cfg ConfigFile
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&cfg); err != nil {
		return nil, fmt.Errorf("hooks: parse %s: %w", path, err)
	}
	if cfg.SchemaVersion != 0 && cfg.SchemaVersion != SchemaVersion {
		return nil, fmt.Errorf(
			"hooks: %s: unsupported schema_version %d (want %d)",
			path,
			cfg.SchemaVersion,
			SchemaVersion,
		)
	}

	out := make([]Spec, 0, len(cfg.Hooks))
	for i, s := range cfg.Hooks {
		if strings.TrimSpace(s.Name) == "" {
			return nil, fmt.Errorf("hooks: %s: hooks[%d].name is required", path, i)
		}
		if s.Phase != PhasePre && s.Phase != PhasePost {
			return nil, fmt.Errorf("hooks: %s: hooks[%d] (%s): invalid phase %q", path, i, s.Name, s.Phase)
		}
		if len(s.Command) == 0 || strings.TrimSpace(s.Command[0]) == "" {
			return nil, fmt.Errorf("hooks: %s: hooks[%d] (%s): command is required", path, i, s.Name)
		}
		if s.TimeoutSeconds < 0 {
			return nil, fmt.Errorf("hooks: %s: hooks[%d] (%s): timeout_seconds must be >= 0", path, i, s.Name)
		}
		s.Source = source
		out = append(out, s)
	}

	return out, nil
}

// RunPre executes all matching pre-hooks synchronously. Any error aborts the mutation.
func (r *Runner) RunPre(ctx context.Context, in Input) error {
	if r == nil || Disabled() {
		return nil
	}
	specs, err := r.Load(in.Root)
	if err != nil {
		return err
	}
	matching := filterSpecs(specs, PhasePre, in.Op)
	if len(matching) == 0 {
		return nil
	}
	payload, err := marshalEnvelope(PhasePre, in)
	if err != nil {
		return err
	}
	for _, spec := range matching {
		if err := r.execOne(ctx, spec, PhasePre, in, payload); err != nil {
			return fmt.Errorf("pre-hook %q failed: %w", spec.Name, err)
		}
	}

	return nil
}

// RunPost executes all matching post-hooks. Errors are logged to Stderr and never fail the caller.
func (r *Runner) RunPost(ctx context.Context, in Input) {
	if r == nil || Disabled() {
		return
	}
	specs, err := r.Load(in.Root)
	if err != nil {
		r.warnf("rbg: warning: load hooks: %v\n", err)
		return
	}
	matching := filterSpecs(specs, PhasePost, in.Op)
	if len(matching) == 0 {
		return
	}
	payload, err := marshalEnvelope(PhasePost, in)
	if err != nil {
		r.warnf("rbg: warning: encode post-hook envelope: %v\n", err)
		return
	}
	for _, spec := range matching {
		if execErr := r.execOne(ctx, spec, PhasePost, in, payload); execErr != nil {
			r.warnf("rbg: warning: post-hook %q failed: %v\n", spec.Name, execErr)
		}
	}
}

func filterSpecs(specs []Spec, phase Phase, op string) []Spec {
	var out []Spec
	for _, s := range specs {
		if s.Phase != phase {
			continue
		}
		if len(s.Ops) == 0 || slices.Contains(s.Ops, "*") || slices.Contains(s.Ops, op) {
			out = append(out, s)
		}
	}

	return out
}

func (r *Runner) execOne(ctx context.Context, spec Spec, phase Phase, in Input, payload []byte) error {
	timeout := DefaultTimeout
	if spec.TimeoutSeconds > 0 {
		timeout = time.Duration(spec.TimeoutSeconds) * time.Second
	}
	hookCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	//nolint:gosec // G204: user-configured hook command loaded from hooks.json
	cmd := exec.CommandContext(hookCtx, spec.Command[0], spec.Command[1:]...)
	cmd.Stdin = bytes.NewReader(payload)
	cmd.Stdout = r.stdoutWriter(in.Actor)
	cmd.Stderr = r.stderrWriter()
	cmd.Env = minimalEnv(phase, in.Op, in.Root)
	cmd.Dir = worktreeTop(in.Root)

	if err := cmd.Run(); err != nil {
		if errors.Is(hookCtx.Err(), context.DeadlineExceeded) {
			return fmt.Errorf("timed out after %s", timeout)
		}
		return fmt.Errorf("run %s: %w", spec.Command[0], err)
	}

	return nil
}

func (r *Runner) stdoutWriter(actor Actor) io.Writer {
	// Never allow a hook to write onto stdio MCP's stdout JSON-RPC stream.
	if actor == ActorMCP {
		if r.Stderr != nil {
			return r.Stderr
		}
		return io.Discard
	}
	if r.Stdout != nil {
		return r.Stdout
	}

	return os.Stderr
}

func (r *Runner) stderrWriter() io.Writer {
	if r.Stderr != nil {
		return r.Stderr
	}

	return os.Stderr
}

func (r *Runner) warnf(format string, args ...any) {
	_, _ = fmt.Fprintf(r.stderrWriter(), format, args...)
}

func marshalEnvelope(phase Phase, in Input) ([]byte, error) {
	id, err := newUUIDv7()
	if err != nil {
		return nil, err
	}
	ids := in.ItemIDs
	if ids == nil {
		ids = []string{}
	}
	absRoot := in.Root
	if resolved, absErr := filepath.Abs(in.Root); absErr == nil {
		absRoot = resolved
	}
	gitMeta := readGitMeta(absRoot)
	env := Envelope{
		SchemaVersion: SchemaVersion,
		EventID:       id,
		HookPhase:     phase,
		Op:            in.Op,
		Actor:         in.Actor,
		Root:          absRoot,
		ItemIDs:       ids,
		Changes:       in.Changes,
		Committed:     in.Committed,
		Branch:        gitMeta.Branch,
		HeadCommit:    gitMeta.HeadCommit,
		BaseCommit:    gitMeta.BaseCommit,
		Dirty:         gitMeta.Dirty,
		Timestamp:     time.Now().UTC(),
	}
	data, err := json.Marshal(env)
	if err != nil {
		return nil, fmt.Errorf("hooks: marshal envelope: %w", err)
	}

	return append(data, '\n'), nil
}

// minimalEnv passes only non-secret runtime basics plus hook phase/op/root metadata.
// Item titles, item bodies, commit messages, and unrelated env secrets are never exposed.
func minimalEnv(phase Phase, op, root string) []string {
	allow := []string{
		"PATH",
		"HOME",
		"XDG_CONFIG_HOME",
		"XDG_STATE_HOME",
		"XDG_CACHE_HOME",
		"TMPDIR",
		"LANG",
		"LC_ALL",
	}
	env := make([]string, 0, len(allow)+hookEnvVars)
	for _, k := range allow {
		if v, ok := os.LookupEnv(k); ok {
			env = append(env, k+"="+v)
		}
	}
	env = append(env,
		"RBG_HOOK_PHASE="+string(phase),
		"RBG_HOOK_OP="+op,
		"RBG_ROOT="+root,
	)

	return env
}

func newUUIDv7() (string, error) {
	var b [uuidV7Bytes]byte
	if _, err := io.ReadFull(rand.Reader, b[:]); err != nil {
		return "", fmt.Errorf("hooks: uuid v7: %w", err)
	}
	var ts [8]byte
	binary.BigEndian.PutUint64(ts[:], uint64(max(0, time.Now().UTC().UnixMilli())))
	copy(b[0:6], ts[2:8])
	b[6] = (b[6] & uuidVersionMask) | uuidVersion7HighNibble
	b[8] = (b[8] & uuidVariantRFC9562Mask) | uuidVariantRFC9562Value

	var out [36]byte
	hex.Encode(out[0:8], b[0:4])
	out[8] = '-'
	hex.Encode(out[9:13], b[4:6])
	out[13] = '-'
	hex.Encode(out[14:18], b[6:8])
	out[18] = '-'
	hex.Encode(out[19:23], b[8:10])
	out[23] = '-'
	hex.Encode(out[24:36], b[10:16])

	return string(out[:]), nil
}
