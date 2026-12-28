# Documentation

Index and conventions for `docs/`. One folder per document type. The folder and the frontmatter `status` tell you what state each document is in.

| Folder | Contains |
|---|---|
| `adr/` | Architecture decisions, numbered, immutable once accepted |
| `plans/` | Scope, phases, and exit criteria |
| `designs/` | How it is built; links to ADRs instead of repeating them |
| `ideas/` | Not yet a plan |
| `guides/` | Current procedures |
| `backlog/` | This repo's own backlog, one file per item, managed with `rbg` |
| `templates/` | Templates for new documents |

## Index

- ADR: [0001 — Backlog: one file per item](adr/0001-backlog-one-file-per-item.md), [0002 — A single Go module at the root](adr/0002-go-module-at-root.md) (superseded by 0009), [0003 — Random id and item schema](adr/0003-random-id-and-item-schema.md), [0007 — The MCP server is a subcommand of rdk](adr/0007-the-mcp-server-is-a-subcommand.md), [0008 — autobacklog is the file adapter](adr/0008-autobacklog-is-the-file-adapter.md), [0009 — The module path and the package layout](adr/0009-module-path-and-package-layout.md) (superseded by 0010), [0010 — Packages live at the module root](adr/0010-packages-at-the-module-root.md), [0011 — The push sends a snapshot DTO owned here](adr/0011-the-push-sends-a-snapshot-dto-owned-here.md) (superseded by 0012), [0012 — The push sends the generated client's Item over gRPC](adr/0012-the-push-sends-the-generated-clients-item.md), [0013 — rdk reads its portal and its repo registry from rdk.toml](adr/0013-rdk-reads-its-registry-from-rdk-toml.md), [0014 — Rename autobacklog to ralvabacklog and the CLI binary from rdk to rbg](adr/0014-rename-to-ralvabacklog-and-rbg.md)
- Guide: [Running CI locally](guides/ci-local.md)
- Guide: [Using the rbg CLI](guides/rbg.md)
- Guide: [The rbg MCP server](guides/rbg-mcp.md)

ADRs 0001, 0003 and 0007 were written in `ralvadocket` and moved here with their history. Their numbers are kept.

## Rules

- Frontmatter on every document, except this README.
- Relative links.
- Validate with `task docs:lint`.

## Diagrams

Three surfaces, one diagram per surface. A diagram that belongs to a doc page is an
inline fenced Mermaid block (GitHub renders fences in place); a diagram browsed on its
own is a `.mmd` file (GitHub renders `.mmd` file views natively); a complex layout is a
`.d2` source rendered to `.svg` and committed. Commit source and rendered `.svg`
together; edit the source, never the SVG; never gitignore the `.svg`. Render with
`task docs:diagrams` (d2 required; mmdc optional for local `.mmd` exports). Sources
live under `docs/diagrams/`; group into domain subfolders as they grow. Conventions:
the d2-architect skill.
