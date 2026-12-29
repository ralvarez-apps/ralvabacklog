# Changelog

## v0.3.0 — 2026-12-29

### Added
- `list_items` takes `include_body` (default false): a plain list returns each item's metadata and path without its markdown body.
- `add_item`, `transition` and `set` accept an `items` array of full per-item payloads as an alternative to their single-item fields (the two forms are mutually exclusive and the handler rejects a mix). A batch returns `item_batch_output`: one `results` entry per element in input order (`index`, `ok`, and `item` or a safe `error`) plus `failed`, so one failed element never drops the successful writes. `item_output.json` is now a `oneOf` of the unchanged single item and the batch output; a single call still returns the bare item.

### Changed
- Schema `$id` URIs are now `https://ralvarez.dev/ralvabacklog/...`.

### Breaking
- Merge the MCP lifecycle tools (`start`, `done`, `reopen`, `archive`, `drop`) into one `transition` tool with an `action` enum, and fold `get_item` into `list_items`, whose new `ids` filter reads one item or several in one call (backed by `backlog.Filter.IDs`). `add_item`, `set` and `transition` now share one `item_output.json` schema instead of a copy each.
- Add the read-only `backlog://projects` MCP resource for the project catalog `list_projects` returns.
- Remove the legacy `rdk` CLI naming and `RDK_*` environment fallbacks; the binary is `rbg`.
- Remove portal snapshot push; `rbg` only manages local backlogs.

## v0.2.0

- Rename the module to `go.ralva.dev/ralvabacklog` and the CLI binary to `rbg`.
- Add the local stdio MCP server over the backlog library (`rbg mcp`, `--read-only`).
- Cache the git dates of a listing by HEAD, batch the MCP write tools, and pin the contract code generator.
