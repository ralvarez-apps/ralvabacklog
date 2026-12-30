---
title: Deduplicate favicon.svg and evaluate adaptive light/dark + apple-touch-icon
priority: p3
section: ralvabacklog
topics:
    - brand
    - favicon
    - site
---
Cross-app brand audit findings:

- `site/public/favicon.svg` (uses `role="img" aria-label="rbg Stategrid mark"`) and `site/public/logo/stategrid/favicon.svg` (uses `<title>rbg — Stategrid (favicon)</title>`) have drifted slightly.
- The favicon is a fixed dark `rx="6"` tile with no `apple-touch-icon.png`.

## Acceptance

- Keep one canonical `favicon.svg` source (copy or symlink/sync to `site/public/favicon.svg`).
- Decide whether to keep the fixed dark `rx="6"` plate (good on both light and dark tabs thanks to padding + contrast) or add a `prefers-color-scheme` variant.
- Add `apple-touch-icon.png` (180x180 opaque) if needed for home-screen bookmarks.
