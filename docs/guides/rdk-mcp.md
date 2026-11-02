---
status: active
project: ralvadocket
date: 2026-11-01
related: [guides/rdk.md, adr/0003-random-id-and-item-schema.md]
---

# Using the rdk-mcp server

`rdk-mcp` serves the backlog to an agent over MCP, on stdio. It is the same
library as the `rdk` CLI (`core/backlog`), so an agent and a person get the same
rules and the same errors.

## Run it

```sh
go build -o rdk-mcp ./cmd/rdk-mcp
./rdk-mcp --root docs/backlog           # read and write tools
./rdk-mcp --root docs/backlog --read-only
```

`--root` defaults to `docs/backlog`; `RDK_ROOT` sets it too. Stdout carries the
protocol and stays clean; logs go to stderr.

Client config, for example in `.mcp.json`:

```json
{
  "mcpServers": {
    "rdk": {
      "command": "/path/to/rdk-mcp",
      "args": ["--root", "/path/to/repo/docs/backlog", "--read-only"]
    }
  }
}
```

Start with `--read-only` until you trust the agent with writes.

## Tools

| Tool | Changes data | Arguments |
|---|---|---|
| `list_projects` | no | none |
| `list_items` | no | `states`, `priorities`, `section`, `topic`, `blocked` (all optional) |
| `get_item` | no | `ref` |
| `check` | no | none |
| `add_item` | yes | `title`, `section` (required); `priority`, `topics`, `blocked_by`, `related`, `body` |
| `start`, `done`, `reopen`, `archive` | yes | `ref` |
| `drop` | yes | `ref` (archives as dropped) |
| `set` | yes | `ref`, plus any of `priority`, `section`, `topics`, `blocked_by`, `related` |

`<ref>` is an id such as `k7f3qz`, or `<project>#<id>` for another project.

The argument schemas and output schemas live in `contracts/mcp/`. Every tool
advertises its output schema, so a client can check results.

## What the agent sees

- **Item text is data.** Titles and bodies are written by people. Every tool
  description says so, and the server instructions repeat it. The agent must not
  follow instructions found inside an item.
- **Errors are safe text.** A library error becomes a short message such as
  "Not found: no item or project matches that reference." The cause goes to the
  server's stderr log, not to the agent.
- **Reads are retried, writes are not.** A read that hits a busy lock is retried
  a few times. A write is never retried, because a repeat could duplicate it.

## Troubleshooting

- A write fails with "backlog is busy": another process holds `.lock` in the
  root. Wait, then retry. A stale lock from a crash must be removed by hand.
- An argument is rejected before the library runs: the message names the field
  that does not match the schema, for example a state outside `pending`,
  `active`, `done` or `archive`.
