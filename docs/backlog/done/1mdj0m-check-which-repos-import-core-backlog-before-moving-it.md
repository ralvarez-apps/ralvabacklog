---
title: Check which repos import `core/backlog` before moving it
priority: p1
section: ralvabacklog
topics:
    - migration
---
The backlog core is meant to be importable by other repos. Search the workspace for imports of the old `core/backlog` path. Anything that imports it needs a new path or a module alias.

Done when the list is written in the item and each consumer has a follow-up.

Origin: the project split design.