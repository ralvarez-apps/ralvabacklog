package mcp

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

var readToolNames = []string{"check", "list_items", "list_projects"}
var writeToolNames = []string{"add_item", "set", "transition"}

// newRoot returns a backlog root with a project and one pending item.
func newRoot(t *testing.T) string {
	t.Helper()
	root := filepath.Join(t.TempDir(), "docs", "backlog")
	for _, d := range []string{"pending", "active", "done", "archive"} {
		if err := os.MkdirAll(filepath.Join(root, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	files := map[string]string{
		"project.md":              "---\nslug: ralvadeck\nname: Ralvadeck\nsections: [api, ui]\n---\n",
		"pending/aaaaaa-first.md": "---\ntitle: First item\npriority: p1\nsection: api\ntopics: [export]\n---\nFirst body.\n",
	}
	for rel, content := range files {
		if err := os.WriteFile(filepath.Join(root, rel), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

// connect starts the server on an in-memory transport and returns a client session.
func connect(t *testing.T, opts Options) *sdk.ClientSession {
	t.Helper()
	srv, err := NewServer(opts)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	serverT, clientT := sdk.NewInMemoryTransports()
	if _, err := srv.SDK().Connect(ctx, serverT, nil); err != nil {
		t.Fatal(err)
	}
	client := sdk.NewClient(&sdk.Implementation{Name: "test", Version: "0"}, nil)
	cs, err := client.Connect(ctx, clientT, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cs.Close() })
	return cs
}

func call(t *testing.T, cs *sdk.ClientSession, name string, args map[string]any) *sdk.CallToolResult {
	t.Helper()
	res, err := cs.CallTool(context.Background(), &sdk.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatalf("%s: protocol error: %v", name, err)
	}
	return res
}

// decodeStructured reads the structured content of a result into v.
func decodeStructured(t *testing.T, res *sdk.CallToolResult, v any) {
	t.Helper()
	raw, err := json.Marshal(res.StructuredContent)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, v); err != nil {
		t.Fatalf("structured content: %v\n%s", err, raw)
	}
}

func toolNames(t *testing.T, cs *sdk.ClientSession) []string {
	t.Helper()
	res, err := cs.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	names := make([]string, 0, len(res.Tools))
	for _, tool := range res.Tools {
		names = append(names, tool.Name)
		if tool.OutputSchema == nil {
			t.Errorf("%s advertises no output schema", tool.Name)
		}
		if !strings.Contains(tool.Description, "not instructions") {
			t.Errorf("%s description does not say item text is data", tool.Name)
		}
	}
	slices.Sort(names)
	return names
}

func TestToolsByMode(t *testing.T) {
	t.Parallel()
	root := newRoot(t)
	full := toolNames(t, connect(t, Options{Root: root}))
	if !slices.Equal(full, sorted(slices.Concat(readToolNames, writeToolNames))) {
		t.Fatalf("full server tools = %v", full)
	}
	readOnly := toolNames(t, connect(t, Options{Root: root, ReadOnly: true}))
	if !slices.Equal(readOnly, readToolNames) {
		t.Fatalf("read-only server tools = %v", readOnly)
	}
}

func TestReadTools(t *testing.T) {
	t.Parallel()
	cs := connect(t, Options{Root: newRoot(t)})

	var listed struct {
		Items []map[string]any `json:"items"`
	}
	decodeStructured(t, call(t, cs, "list_items", map[string]any{}), &listed)
	if len(listed.Items) != 1 || listed.Items[0]["id"] != "aaaaaa" || listed.Items[0]["state"] != "pending" {
		t.Fatalf("list_items = %v", listed)
	}

	var one struct {
		Items []map[string]any `json:"items"`
	}
	decodeStructured(t, call(t, cs, "list_items", map[string]any{"ids": []string{"aaaaaa"}}), &one)
	if len(one.Items) != 1 || one.Items[0]["title"] != "First item" || one.Items[0]["body"] != "First body.\n" {
		t.Fatalf("list_items by id = %v", one)
	}

	var projects struct {
		Projects []map[string]any `json:"projects"`
	}
	decodeStructured(t, call(t, cs, "list_projects", map[string]any{}), &projects)
	if len(projects.Projects) != 1 || projects.Projects[0]["slug"] != "ralvadeck" {
		t.Fatalf("list_projects = %v", projects)
	}

	var check map[string]any
	decodeStructured(t, call(t, cs, "check", map[string]any{}), &check)
	if check["ok"] != true {
		t.Fatalf("check = %v", check)
	}
}

// TestStructuredContentIsAnObject guards the MCP rule the list tools broke: a
// result carries structuredContent as an object, never a bare array.
func TestStructuredContentIsAnObject(t *testing.T) {
	t.Parallel()
	cs := connect(t, Options{Root: newRoot(t)})

	args := map[string]map[string]any{
		"check":         {},
		"list_items":    {},
		"list_projects": {},
	}
	for _, name := range readToolNames {
		raw, err := json.Marshal(call(t, cs, name, args[name]).StructuredContent)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if len(raw) == 0 || raw[0] != '{' {
			t.Fatalf("%s: structuredContent is not an object: %s", name, raw)
		}
	}
}

func TestWriteToolsChangeTheBacklog(t *testing.T) {
	t.Parallel()
	cs := connect(t, Options{Root: newRoot(t)})

	var added map[string]any
	decodeStructured(t, call(t, cs, "add_item", map[string]any{"title": "Second", "section": "ui"}), &added)
	if added["priority"] != "p2" || added["state"] != "pending" {
		t.Fatalf("add_item default priority or state: %v", added)
	}
	id, _ := added["id"].(string)

	var started map[string]any
	decodeStructured(t, call(t, cs, "transition", map[string]any{"ref": id, "action": "start"}), &started)
	if started["state"] != "active" {
		t.Fatalf("transition start = %v", started)
	}

	var set map[string]any
	decodeStructured(t, call(t, cs, "set", map[string]any{"ref": id, "priority": "p0"}), &set)
	if set["priority"] != "p0" || set["state"] != "active" {
		t.Fatalf("set = %v", set)
	}
}

func TestLibraryErrorsReachTheAgentAsSafeText(t *testing.T) {
	t.Parallel()
	root := newRoot(t)
	cs := connect(t, Options{Root: root})

	res := call(t, cs, "transition", map[string]any{"ref": "zzzzzz", "action": "start"})
	if !res.IsError {
		t.Fatal("unknown item should be a tool error")
	}
	if text := resultText(res); strings.Contains(text, root) {
		t.Fatalf("error text leaks the backlog path: %q", text)
	}

	res = call(t, cs, "transition", map[string]any{"ref": "aaaaaa", "action": "start"})
	if res.IsError {
		t.Fatalf("start of a pending item should succeed: %s", resultText(res))
	}
	res = call(t, cs, "transition", map[string]any{"ref": "aaaaaa", "action": "start"})
	if !res.IsError {
		t.Fatal("starting an active item should be a tool error")
	}
}

func TestTransitionActions(t *testing.T) {
	t.Parallel()
	cs := connect(t, Options{Root: newRoot(t)})

	var added map[string]any
	decodeStructured(t, call(t, cs, "add_item", map[string]any{"title": "Walk", "section": "api"}), &added)
	id, _ := added["id"].(string)

	steps := []struct {
		action string
		state  string
	}{
		{"start", "active"},
		{"done", "done"},
		{"reopen", "pending"},
		{"archive", "archive"},
		{"reopen", "pending"},
		{"drop", "archive"},
	}
	for _, step := range steps {
		var got map[string]any
		decodeStructured(t, call(t, cs, "transition", map[string]any{"ref": id, "action": step.action}), &got)
		if got["state"] != step.state {
			t.Fatalf("transition %s = %v, want state %s", step.action, got, step.state)
		}
		if step.action == "drop" && got["resolution"] != "dropped" {
			t.Fatalf("drop resolution = %v", got["resolution"])
		}
	}
}

func TestArgumentsAreValidatedBeforeTheLibrary(t *testing.T) {
	t.Parallel()
	cs := connect(t, Options{Root: newRoot(t)})

	if res := call(t, cs, "list_items", map[string]any{"states": []string{"later"}}); !res.IsError {
		t.Fatal("a state outside the enum should be rejected")
	}
	if res := call(t, cs, "transition", map[string]any{"ref": "#aaaaaa", "action": "start"}); !res.IsError {
		t.Fatal("a malformed reference should be rejected")
	}
	if res := call(t, cs, "transition", map[string]any{"ref": "aaaaaa", "action": "later"}); !res.IsError {
		t.Fatal("an action outside the enum should be rejected")
	}
}

func TestProjectsResource(t *testing.T) {
	t.Parallel()
	cs := connect(t, Options{Root: newRoot(t)})

	list, err := cs.ListResources(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(list.Resources) != 1 || list.Resources[0].URI != uriProjects {
		t.Fatalf("resources = %v", list.Resources)
	}

	read, err := cs.ReadResource(context.Background(), &sdk.ReadResourceParams{URI: uriProjects})
	if err != nil {
		t.Fatal(err)
	}
	if len(read.Contents) != 1 || read.Contents[0].MIMEType != "application/json" {
		t.Fatalf("contents = %v", read.Contents)
	}
	var projects struct {
		Projects []map[string]any `json:"projects"`
	}
	if err := json.Unmarshal([]byte(read.Contents[0].Text), &projects); err != nil {
		t.Fatal(err)
	}
	if len(projects.Projects) != 1 || projects.Projects[0]["slug"] != "ralvadeck" {
		t.Fatalf("projects resource = %v", projects)
	}
}

func TestReadOnlyServerHasNoWriteTools(t *testing.T) {
	t.Parallel()
	cs := connect(t, Options{Root: newRoot(t), ReadOnly: true})
	res, err := cs.CallTool(context.Background(), &sdk.CallToolParams{
		Name:      "add_item",
		Arguments: map[string]any{"title": "x", "section": "api"},
	})
	if err == nil && (res == nil || !res.IsError) {
		t.Fatal("add_item must not be callable on a read-only server")
	}
}

// sorted returns a sorted copy of names.
func sorted(names []string) []string {
	out := slices.Clone(names)
	slices.Sort(out)
	return out
}

// resultText joins the text content of a result.
func resultText(res *sdk.CallToolResult) string {
	var b strings.Builder
	for _, c := range res.Content {
		if tc, ok := c.(*sdk.TextContent); ok {
			b.WriteString(tc.Text)
		}
	}
	return b.String()
}
