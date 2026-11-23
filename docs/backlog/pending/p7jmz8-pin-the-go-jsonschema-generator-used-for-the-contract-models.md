---
title: Pin the go-jsonschema generator used for the contract models
priority: p3
section: autobacklog
topics:
    - codegen
---
Both `task mcp:generate` and `task contracts:generate` run `go run github.com/atombender/go-jsonschema@latest`, so the committed generated files depend on the latest release at regeneration time.

Add the generator as a `tool` directive in `go.mod` (or pin the exact version in `scripts/gen_contract_models.py` and the Taskfile) and use it in both tasks. Done when a clean checkout regenerates the same files.
