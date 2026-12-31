---
title: Migrate YAML parsing from gopkg.in/yaml.v3 to go.yaml.in/yaml/v3
priority: p2
section: tech-debt
topics:
    - go-review-2026-12-31
    - yaml-v3
---
## Context
Modernize the direct YAML dependency in root module (`backlog/frontmatter.go`, `backlog/migrate.go`): `gopkg.in/yaml.v3` is superseded by the maintained `go.yaml.in/yaml/v3` module (already used elsewhere in the portfolio). No behavior change intended.

## Tasks
- [x] Replace `gopkg.in/yaml.v3` imports with `go.yaml.in/yaml/v3` in the module(s) above; update `go.mod`/`go.sum` (remove the old require when no direct/indirect use remains).
- [x] Preserve YAML tags, ordering, frontmatter parsing and error semantics; add/adjust tests where behavior is touched.
- [x] Run gofmt, relevant `go test ./...`, `go vet`, and `rbg check --root docs/backlog`; commit with a clear Conventional Commit.
