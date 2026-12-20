# Changelog

## Unreleased

### Added
- `list_items` takes `include_body` (default false): a plain list returns each item's metadata and path without its markdown body.
- `add_item`, `transition` and `set` accept an `items` array of full per-item payloads as an alternative to their single-item fields (the two forms are mutually exclusive and the handler rejects a mix). A batch returns `item_batch_output`: one `results` entry per element in input order (`index`, `ok`, and `item` or a safe `error`) plus `failed`, so one failed element never drops the successful writes. `item_output.json` is now a `oneOf` of the unchanged single item and the batch output; a single call still returns the bare item.

### Breaking
- Merge the MCP lifecycle tools (`start`, `done`, `reopen`, `archive`, `drop`) into one `transition` tool with an `action` enum, and fold `get_item` into `list_items`, whose new `ids` filter reads one item or several in one call (backed by `backlog.Filter.IDs`). `add_item`, `set` and `transition` now share one `item_output.json` schema instead of a copy each.
- Add the read-only `backlog://projects` MCP resource for the project catalog `list_projects` returns.
- Remove `cmd/rdk` shim, `cli.RunShim`, `RDK_*` env fallbacks, and the `build:rdk` task (`jxz51q`).
- Remove portal snapshot push (`rbg push`, `portal/`, `internal/config/`, `internal/pushstate/`, `contrib/systemd/`, `docs/guides/systemd.md`) and drop the `go.ralva.dev/ralvadocket/client` dependency; snapshot push now lives in `ralvadocket`'s unified `rdk` CLI (`rdk backlog push`).

## v0.1.0 — 2026-11-30

The first tagged release: `rdk` on `go.ralva.dev/autobacklog` with `rdk push` over gRPC, the `rdk.toml`
registry, and the MCP server.

- The config directory and path expansion come from `go.ralva.dev/lib/config`
  (`AppConfigDir`/`Expand`), so a `~` or `$VAR` in a repo path is resolved by the shared helper and an
  unset variable is still an error.
- Adopt `go.ralva.dev/lib/term/cli`'s root scaffold: `rdk` builds its tree with `cli.NewRoot` and exits
  through `cli.Run`, passing `backlog.Classify` as the classifier, so the local exit-code switch and
  `buildVersion` are gone. `rdk --version` now prints `rdk <version> (commit ..., built ..., go...)`
  instead of `rdk version <version>`.

- Move `rdk`, `core/backlog`, `core/gitdates`, `contracts/yaml`, `contracts/mcp`, `transport/mcp` and ADRs 0001, 0003 and 0007 here from `ralvadocket`, with their history.
- Rename the module to `github.com/ralvarez-apps/autobacklog` and the schema `$id` URIs to `ralvarez.dev/autobacklog`.
- Move the module path to `go.ralva.dev/autobacklog`; the Go libraries it requires moved to `go.ralva.dev` too.
- Add the repo skeleton: Taskfile, mise pins, golangci-lint, CI workflow, pre-commit, docs skeleton, `AGENTS.md`.
- Add ADR 0008: autobacklog is the file adapter, in its own repo.
- Fix `rdk list` and the MCP `list_items` and `get_item` tools hanging on repos with a commit that moves many files outside the backlog: `gitdates` now diffs only the backlog subtree. `backlog.List`, `backlog.Get`, `gitdates.ForTree` and `gitdates.ForFile` take a `context.Context`, so a cancelled MCP request stops the history walk.
- Register the `rdk` MCP server in `.mcp.json` with `rdk mcp install --read-only`, move `opencode.json` to the `mcp.servers` layout OpenCode 2 writes, and document the install, `PATH` and shim caveats in the MCP guide.
- Add `portal` and its `NewItem` mapping: the parsed item becomes the portal's `Item`, with the state and path from the folder, the dates from git, empty arrays instead of null, and null dates for an item no commit has seen yet.
- Move the MCP tool schemas to `contracts/schema/mcp` and name the package `mcp`, so directory and package agree; `mcp/server.go` aliases the import as `mcpschema` because it is itself package `mcp`.
- Flatten the packages to the module root (`backlog/`, `gitdates/`, `portal/`), move the MCP adapter to `internal/mcp/`, and rename `push` to `portal` and `ItemFromBacklog` to `NewItem` (ADR 0010).
- Rename the `backlog.NewItem` input type to `backlog.Draft`: `New*` stays for constructors.
- Fix the `list_projects` and `list_items` MCP tools: they return an object (`{"projects": [...]}`, `{"items": [...]}`) because `structuredContent` must be a record, and a spec-compliant client rejected the bare arrays. The output schemas follow, `check` returns a typed record instead of a map, and a test asserts every read tool's result is an object.
- Rename `backlog.ListItems` to `backlog.List` and `backlog.GetItem` to `backlog.Get`, so the reads use the same bare verbs as `Add`, `Start`, `Done` and `Set`; move the types from `types.go` into `item.go` and `project.go`.
- Add `rdk --version`: it prints the module version and the short VCS revision from `debug.ReadBuildInfo`, so a stale shim or `GOBIN` binary is visible.
- Cache the git dates of a listing by HEAD: the MCP server keeps them in `gitdates.Cache` (through `backlog.Reader`) and drops them when HEAD moves, so `list_items` and `get_item` walk the history once per commit instead of once per call.
- Add ADR 0011 and accept ADR 0008: `rdk push` sends `portal.Item`, a copy of the portal's `Item` contract owned here, so the push does not wait for `ralvadocket`'s generated client. `portal/contract_test.go` pins the wire keys to the contract in both directions.
- Bump `go.ralva.dev/lib/mcpserver` to v0.14.0: the client config package moved from `config` to `clientconfig` and `rdk mcp install` follows it.
- Add `rdk push`: it builds the whole estate of one project — identity, every item with its state, path and
  git dates, and the HEAD commit — and sends it with `BacklogIngestService.PushSnapshot`. The wire type is
  `ralvadocket`'s generated client (ADR 0012), so `portal.Item` and its contract test are gone; the client is
  required at its tag, `go.ralva.dev/ralvadocket/client v0.1.0`. A second push of the same estate reports no change.
- Add `gitdates.Head`, the commit a backlog root was read at, which the snapshot carries.
- Map a portal failure to the CLI's exit codes: a rejected snapshot is 3, a missing project 4, a conflict 5,
  and an unreachable portal or a rejected token 6.
- Read the client config from `rdk.toml` through the house loaders (`go.ralva.dev/lib/config/viper` and
  `go.ralva.dev/lib/config`): `portal`, `token-env`, `timeout` and a `[[repos]]` registry, with flag >
  environment > file > default precedence and the token honored through `<VAR>_FILE`. `rdk push` with no
  flags pushes every repo in the registry, and `--root` keeps the single-backlog form (ADR 0013).
- Respect a repo's `visibility`: `titles-only` sends no body, emptied at the mapping so it cannot leak.
- Default an employer repo to `titles-only`: `[[repos]]` takes `employer = true`, and a repo without an
  explicit `visibility` sends titles only when marked, full otherwise. The flag stays local, so a push
  never asks the portal what may leave the laptop (ralvadocket ADR 0016).
- Resolve a repo path's `$VAR`/`${VAR}` too, fail on one that is not set, and reject a git remote with a
  message instead of reading it as a path.
- Classify a portal failure with `portal.Classify`: the reason the server attaches maps to the house error
  kinds, so `rdk push` reports the same exit codes as every other command without a gRPC switch of its own.
- Say in `AGENTS.md` that mockups and the web belong to `ralvadocket`: this repo owns the file adapter, not a screen.
- Add `rdk push --dry-run` and `--watch`: a dry run builds each snapshot without dialing and compares it
  with the fingerprint of this machine's last successful push (`$XDG_STATE_HOME/rdk/push`; `unknown` before
  the first), and watch re-pushes a changed backlog or git ref after `--debounce` (default `500ms`).
- Ship an optional systemd user service and timer in `contrib/systemd/` and the guide
  `docs/guides/systemd.md`: periodic `rdk push`, the registry pinned with `CONFIG_FILE_rdk`, and the token
  staged with `LoadCredential` through `RDK_PORTAL_TOKEN_FILE`, never in the unit or the process
  environment. Pushing by hand stays the default; the guide says so and says what a tick costs.
- Correct the README: `rdk push` waits on the portal's snapshot endpoint (`ralvadocket#capbpx`), not on the generated client, which only replaces `portal.Item` later (ADR 0011).
