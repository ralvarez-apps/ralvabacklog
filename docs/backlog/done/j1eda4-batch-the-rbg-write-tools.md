---
title: Batch the rbg write tools
priority: p2
section: ralvabacklog
topics:
    - mcp
---
`transition`, `set`, and `add_item` handled one item per call, so moving or editing a group meant one MCP call and one approval per item.

Scope:
- Accept either the single-item fields or an `items` array of full per-item payloads, mutually exclusive, validated in the handler.
- Keep the single output byte-for-byte; batch calls return ordered per-item results (`index`, `ok`, `item?`, `error?`) plus `failed`, continuing after a failure.
- Model the output as a `oneOf` of the item and batch schemas, regenerate the MCP types, and update the guide, changelog, and tests (single shape, batch order, partial failure, mixed/empty forms).

Done when each write tool accepts both forms, `task mcp:gen` is stable, and the repo tests pass.
