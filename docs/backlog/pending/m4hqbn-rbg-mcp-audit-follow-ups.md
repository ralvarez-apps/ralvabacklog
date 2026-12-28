---
title: rbg MCP audit follow-ups
priority: p2
section: ralvabacklog
topics:
    - mcp
---
Follow-up of the MCP audit in ~/Dev/active/projects/ralvarez-apps/ralvabacklog/docs/reviews/2026-12-20-rbg.md.

## Recommendation
1. Add an include-body/details flag to list_items.
2. Trim the repeated dataNote.
3. No merges, batches, prompts or resources.

Status 2026-12-20: `list_items` gained `include_body` (default false) and the repeated `dataNote` left the 6 tool descriptions (kept once in instructions). Nothing remains.

Status 2026-12-20: `transition` now declares destructive (it can `drop`); test added. Nothing else remains.
