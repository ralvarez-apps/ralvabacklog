---
title: Create architecture diagrams from the design docs
priority: p2
section: diagrams
topics:
    - diagrams
---
Audit 2026-12-27 (diagram coverage): nothing visual describes the architecture yet; the documentation carries it as prose only.
Work:
- read the docs and draw the system architecture plus the 2-3 most
  load-bearing flows in `docs/diagrams/` (`.mmd` for simple, `.d2` for complex);
  commit each `.svg` and add `docs/diagrams/README.md`;
- the pipeline task and rule are already in place;
Done means: a reader can see the architecture and its main flows from
`docs/diagrams/` without reading the design docs.
