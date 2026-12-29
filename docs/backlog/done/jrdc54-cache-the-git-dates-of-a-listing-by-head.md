---
title: Cache the git dates of a listing by HEAD
priority: p3
section: ralvabacklog
topics:
    - perf
---
`ListItems` and `GetItem` walk the history on every call, so the MCP `list_items` and `get_item` repeat it. After the subtree-diff fix a listing takes about 1 s on a repo with 2,400 commits, so this is an optimization, not a fix.

Key the dates on the HEAD hash and the backlog prefix, keep them in the MCP server process, and drop them when HEAD moves. Prove it with a test that counts walks, not elapsed time.
