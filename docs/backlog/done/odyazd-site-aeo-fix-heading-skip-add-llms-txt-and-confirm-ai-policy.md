---
title: 'Site AEO: fix heading skip, optional llms.txt and AI-crawler policy'
priority: p3
section: ralvabacklog
---
2026-12-31 `audit_aeo.py site/dist` check:
- `defect: 0`, `raw_word_count=1164`, `h1=1`.
- `warn`: `heading-level-skip` (`h1->h3`).
- `gap`: `llms-missing`, `llms-full-missing` (optional; Google Search ignores `llms.txt`).

Done means: fix the `h1->h3` heading skip, decide whether to ship `site/public/llms.txt` and explicit AI-crawler rules in `robots.txt`, and verify live responses with `aeo-reviewer`.

Done 2026-12-31: fixed `h1->h3` skip in `site/src/components/scene/SceneInspector.tsx` (+ CSS parity in `site/src/styles/scene.css`) and emitted `dist/llms.txt` for all 7 routes on `https://rbg.ralva.dev/` in `site/scripts/prerender.mjs` (`SITE_URL`-gated). `audit_aeo.py site/dist` reports `defect: 0, warn: 0, gap: 1` (`llms-full-missing` optional). `robots.txt` stays allow-all pending owner decision.
