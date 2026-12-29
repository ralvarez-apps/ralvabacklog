---
title: Adopt the Stategrid logo across the site
priority: p3
section: ralvabacklog
topics:
    - site
    - brand
---
Replaced the Strata mark with the Stategrid logo across the public site and stored the complete SVG kit.

## What changed

- `site/src/components/BrandMark.tsx`: Stategrid 2x2 state grid (pending frame, active chamfered block, done bars, archive bracket) shared by header, emblem, 3D core and SVG fallback.
- `site/src/components/scene/sceneGeometry.ts` and `SceneSvgFallback.tsx`: 3D core and isometric fallback render the Stategrid geometry.
- `site/public/logo/stategrid/`: mark dark/light/mono, exact 46x32 wordmark dark/light, lockups and favicon; removed `site/public/logo/strata/`.
- `site/public/favicon.svg`, regenerated `site/public/og.png`, updated brand animations/tokens and `site/README.md`.

## Verification

- `task ci` passes.
- `task site:check` passes (7 routes, axe, overflow, strict CSP, headers).
- All Stategrid SVGs validated as XML.
