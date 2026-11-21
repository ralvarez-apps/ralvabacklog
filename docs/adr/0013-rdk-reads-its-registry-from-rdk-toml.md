---
adr: 13
status: accepted
date: 2026-11-21
project: autobacklog
related: [adr/0010-packages-at-the-module-root.md, adr/0012-the-push-sends-the-generated-clients-item.md]
---

# rdk reads its portal and its repo registry from rdk.toml

## Context

`rdk push` took `--portal`, `--token-env` and `--root` on every call, so pushing the estate meant one
invocation per repo with the address repeated. The split design and item `xfrsc9` call for a client config: a
TOML file that lists local repos by path or remote, so the server never learns paths, and `rdk push` with no
flags pushes the estate.

The house already has the two pieces: `go.ralva.dev/lib/config/viper` loads one struct with flag >
environment > TOML > default precedence and rejects keys the struct does not consume, and
`go.ralva.dev/lib/config` resolves a `<VAR>_FILE` credential so a deployment can mount the token as a file.
Reimplementing either would be a second convention for the same problem.

## Decision

- `rdk.toml` lives in `$XDG_CONFIG_HOME/rdk` (or `~/.config/rdk`); `CONFIG_FILE_rdk` points at another file.
  The loader is `go.ralva.dev/lib/config/viper`, so precedence and unknown-key handling are the house ones.
- The keys are `portal`, `token-env`, `timeout` and a `[[repos]]` array. A repo has `path` (a leading `~` is
  expanded, a relative path means relative to the working directory), `root` (empty means `docs/backlog`) and
  `visibility` (`full` or `titles-only`). The server never learns a path.
- `--root` switches to single-repo mode and ignores the registry. Without it, `rdk push` pushes every repo in
  the file, in file order.
- The token is read from the variable `token-env` names, honoring `<VAR>_FILE`, and never from the file
  itself.
- `visibility = "titles-only"` sends no body. The mapping empties the field rather than redacting it, so
  there is nothing to leak.

## Consequences

- One invocation pushes the estate, and the token can come from an environment variable, a mounted file or a
  systemd `LoadCredential=`.
- A typo in the file fails at load with the key named; an unknown visibility fails validation.
- A push stops at the first repo that fails, so the rows before it are already on the portal and the ones
  after it are not. `--dry-run` and `--watch` (`mcpxzb`) are the next step, and they iterate the same list.
- Visibility is per repo today. A single repo holding both public and private projects would need a finer
  rule, which nothing asks for yet.
- The registry lists paths, so the file is personal; it lives outside the repo and is not committed.
