---
title: 'Fix the list MCP tools: an array is not valid structuredContent'
priority: p1
section: ralvabacklog
topics:
    - mcp
    - contract
---
The MCP server rejects both list tools at runtime: `Invalid result for tools/call: invalid_type at structuredContent, expected record, received array`. `list_projects` failed this way on 2026-11-21 from OpenCode.

`contracts/schema/mcp/list_projects_output.json` and `list_items_output.json` declare `"type": "array"`, and the handlers return a bare slice, but the MCP layer takes the structured result as a record.

Fix: wrap both payloads in an object (`{"projects": [...]}`, `{"items": [...]}`), update the two schemas, the handlers, and any guide that shows the output. Done when an MCP client calls both tools and gets data back.

**2026-11-21: done.** Both payloads are objects now (`{"projects": [...]}`, `{"items": [...]}`), the output
schemas follow, and `check` returns a typed record. `TestStructuredContentIsAnObject` asserts that every read
tool's `structuredContent` marshals to an object, so an array cannot come back.
