---
title: Design backlog event hooks for Snap integration
priority: p2
section: ralvabacklog
topics:
    - ralvabacklog
    - design
---
Design event hooks for the backlog so `Snap` (the capture and bug-report tool: browser extension, service and React widget) can integrate without `ralvabacklog` importing it.

## Why

Snap captures bug reports and feedback; the backlog stores the items. Today there is no extension point between them: neither a way for a Snap capture to land as a backlog item, nor a way for an external tool to react when an item is added or changes state. Both directions must stay outside this repo's core (no Snap dependency here), behind a hook contract owned by the library.

## Open questions

- Direction: outbound events on write (`add`, `start`, `done`, `reopen`, `archive`, `drop`, `set`) so a configured command or plugin runs, inbound adapter so Snap can produce items through the library, or both.
- Where the hook lives: library callback/interface, a command run by the CLI after each write, or MCP tools that Snap calls. Keep the one-write-path rule: a hook must not edit files itself.
- Delivery guarantees: best-effort and non-blocking (a failing hook never aborts or corrupts the write, like the git-hook item `a9nmsa`), logging, timeout, env/secret handling (no tokens in config), idempotency and ordering.
- Which events carry what payload: item id, state, project, changed fields, actor; hooks on read paths or only on writes.
- Per-repo opt-in and disabling; interaction with `--commit`.
- Whether Snap integration is capture-to-item, item-to-Snap notification, or both, and who owns the Snap side.

## Done when

A design doc (and ADR if it fixes a contract) records the hook points and their semantics, and the chosen Snap integration shape is sketched against them. Nothing implemented yet.
