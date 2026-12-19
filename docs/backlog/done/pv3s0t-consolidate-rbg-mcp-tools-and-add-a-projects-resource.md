---
title: Consolidate rbg MCP tools and add a projects resource
priority: p2
section: ralvabacklog
topics:
    - mcp
---
The `rbg mcp` server exposed 12 tools with duplicated JSON schemas, and the five lifecycle moves plus single-item lookup each needed their own call.

Scope:
- Merge `start|done|reopen|archive|drop` into `transition` with an `action` enum, keeping each action's allowed source states.
- Fold `get_item` into `list_items` with an `ids` filter and the same per-item fields.
- Share one item output schema across `add_item`, `set`, and `transition`, delete the duplicated schema files, and regenerate the MCP types.
- Add a read-only `backlog://projects` resource over the project catalog.

Done when the MCP surface is 6 tools plus the resource, the generated schemas are stable, and the repo gate is green.
