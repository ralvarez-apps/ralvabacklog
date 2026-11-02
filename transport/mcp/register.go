package mcp

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
)

// The two files an MCP client reads. Claude Code keeps its servers under
// "mcpServers" in .mcp.json; OpenCode keeps them under "mcp" in opencode.json.
const (
	claudeFile    = ".mcp.json"
	claudeKey     = "mcpServers"
	openCodeFile  = "opencode.json"
	openCodeKey   = "mcp"
	serverCommand = "rdk"
	serverArgs    = "mcp"
)

// Tools selects which client configs Install writes.
const (
	ToolClaude   = "claude-code"
	ToolOpenCode = "opencode"
	ToolAll      = "all"
)

// InstallOptions configures Install.
type InstallOptions struct {
	// Dir is the project root.
	Dir string
	// Name is the key the server is registered under. Defaults to "rdk".
	Name string
	// ReadOnly registers the server with --read-only, so the client only sees
	// the tools that do not change the backlog.
	ReadOnly bool
	// Tools is ToolClaude, ToolOpenCode or ToolAll. Empty means ToolAll.
	Tools string
}

// Install writes the rdk server into .mcp.json and/or opencode.json, preserving
// every other key and server. It is idempotent and returns the paths written.
func Install(opts InstallOptions) ([]string, error) {
	name := opts.Name
	if name == "" {
		name = "rdk"
	}
	tools := opts.Tools
	if tools == "" {
		tools = ToolAll
	}

	var paths []string
	if tools == ToolClaude || tools == ToolAll {
		path, err := install(filepath.Join(opts.Dir, claudeFile), claudeKey, name, claudeEntry(opts.ReadOnly))
		if err != nil {
			return nil, err
		}
		paths = append(paths, path)
	}
	if tools == ToolOpenCode || tools == ToolAll {
		path, err := install(filepath.Join(opts.Dir, openCodeFile), openCodeKey, name, openCodeEntry(opts.ReadOnly))
		if err != nil {
			return nil, err
		}
		paths = append(paths, path)
	}
	if len(paths) == 0 {
		return nil, fmt.Errorf("unknown tool %q: use %s, %s or %s", tools, ToolClaude, ToolOpenCode, ToolAll)
	}
	return paths, nil
}

// claudeEntry is the .mcp.json shape: a command and its arguments.
func claudeEntry(readOnly bool) map[string]any {
	args := []any{serverArgs}
	if readOnly {
		args = append(args, "--read-only")
	}
	return map[string]any{"command": serverCommand, "args": args}
}

// openCodeEntry is the opencode.json shape: a local server with its command as
// one array.
func openCodeEntry(readOnly bool) map[string]any {
	cmd := []any{serverCommand, serverArgs}
	if readOnly {
		cmd = append(cmd, "--read-only")
	}
	return map[string]any{"type": "local", "command": cmd, "enabled": true}
}

func install(path, key, name string, entry map[string]any) (string, error) {
	cfg, err := readConfig(path)
	if err != nil {
		return "", err
	}
	servers, ok := cfg[key].(map[string]any)
	if !ok {
		servers = make(map[string]any)
	}
	if reflect.DeepEqual(servers[name], entry) {
		return path, nil
	}
	servers[name] = entry
	cfg[key] = servers
	if err = writeConfig(path, cfg); err != nil {
		return "", err
	}
	return path, nil
}

// readConfig decodes a JSON object, keeping numbers as they were and returning
// an empty object when the file does not exist.
func readConfig(path string) (map[string]any, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return map[string]any{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	cfg := map[string]any{}
	if len(bytes.TrimSpace(data)) == 0 {
		return cfg, nil
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	if err = dec.Decode(&cfg); err != nil {
		return nil, fmt.Errorf("%s is not a JSON object: %w", path, err)
	}
	return cfg, nil
}

// writeConfig writes the object with two-space indentation and a trailing
// newline, the shape the rest of the repo's JSON files use.
func writeConfig(path string, cfg map[string]any) error {
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return fmt.Errorf("encode %s: %w", path, err)
	}
	if err = os.WriteFile(path, append(data, '\n'), 0o644); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	return nil
}
