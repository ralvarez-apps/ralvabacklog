// Package mcpschema embeds the JSON Schemas of the rdk MCP tools. Each tool has
// <tool>_arguments.json and <tool>_output.json. The schemas are the contract the
// server advertises; the handlers in transport/mcp must match them.
//
// The go:embed directive cannot reach outside its own package tree, so the
// schemas are embedded here, next to the files, and handed to mcpkit as an fs.FS.
package mcpschema

import "embed"

// FS holds every tool schema of this directory.
//
//go:embed *.json
var FS embed.FS
