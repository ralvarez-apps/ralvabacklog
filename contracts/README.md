# contracts

Sources of the wire and file formats this repo speaks, and the generated code
that comes from them.

## Sources (hand-written)

- `schema/mcp/*.json` - MCP tool arguments and outputs.
- `yaml/*.schema.yaml` - backlog item and project frontmatter.

## Generated (never edited by hand)

The tree under `gen/` is generated, in the module that owns the source:

- `gen/go/mcp/types.gen.go` - from `schema/mcp/`, by `task mcp:gen`.
- `gen/go/backlog/models.gen.go` - from `yaml/`, by `task contracts:gen`.

`task mcp:check` and `task contracts:check` fail when a generated file drifts
from its source.
