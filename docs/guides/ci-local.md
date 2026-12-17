---
status: active
project: ralvabacklog
date: 2026-11-04
related: []
---

# Running CI locally

## When to use it

Before every commit, and before calling a change done.

## Steps

1. Install the tools with `mise install` (Go, task, act, Python and golangci-lint; versions are in `mise.toml`).
2. Validate with `task ci`. It runs fmt, vet, `golangci-lint run` and `golangci-lint fmt --diff` against `.golangci.yml` (the go-architect template), build, test, docs:lint and the backlog check, the same as the CI job.
3. Run the workflow in a container with `act workflow_dispatch -W .github/workflows/ci.yml`. It requires Docker.
4. Install the pre-commit hooks once with `pre-commit install`. It requires `pre-commit` on the PATH, for example with `pipx install pre-commit`.

## Why `workflow_dispatch`

The workflow only runs when triggered manually on GitHub. That way no runner minutes are consumed, and day-to-day validation happens with `act`. It is the same policy as `finance-platform`. To run on every push, change `on:` to `push` and `pull_request`.
