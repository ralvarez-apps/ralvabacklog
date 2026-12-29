---
title: Pin the go-jsonschema generator used for the contract models
priority: p3
section: ralvabacklog
topics:
    - codegen
---
Both `task mcp:gen` and `task contracts:gen` run `go run github.com/atombender/go-jsonschema@latest`, so the committed generated files depend on the latest release at regeneration time.

Add the generator as a `tool` directive in `go.mod` (or pin the exact version in `scripts/gen_contract_models.py` and the Taskfile) and use it in both tasks. Done when a clean checkout regenerates the same files.

**2026-11-30: done in `8312cde`.** `go get -tool github.com/atombender/go-jsonschema@latest` pinned
`v0.24.1` as a `tool` directive beside sqlc; `task mcp:gen` and `scripts/gen_contract_models.py` now call
`go tool go-jsonschema`, and both generated files regenerate byte-identical under the pin. Bumping the
generator is a `go get -tool ...@vX` with the regenerated models in the same commit.
