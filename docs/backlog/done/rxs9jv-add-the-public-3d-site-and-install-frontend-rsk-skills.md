---
title: Add the public 3D site and install frontend rsk skills
priority: p2
section: ralvabacklog
topics:
    - site
    - skills
---
Landed the public static site in `site/` with an interactive Three.js backlog explorer, installed the frontend/site/landing rsk skills, and documented the new tasks and workflows.

## What changed

- `rsk` project initialized for claude-code, opencode and antigravity; installed `frontend-design`, `landing-page-designer`, `website-concept-designer`, `ui-ux-architect`, `react-architect`, `typescript-architect`, `seo-reviewer`, `mockup-architect`, `app-planner` and pinned `rsk-guide`.
- `site/`: React 19 + strict TypeScript + Vite + `@ralvarez-ts/tokens` + `@ralvarez-ts/ui-landing`; 7 prerendered routes (`/`, `/concepts`, `/quickstart`, `/cli`, `/mcp`, `/contracts`, `/changelog`), strict CSP hash in `_headers`, 1200x630 `og.png`, generated counts from Go source and this repo's real backlog.
- 3D explorer (`site/src/components/BacklogScene.tsx`, `site/src/components/scene/`): States with real backlog item cards and lifecycle journeys, Modules, MCP and Git dates views; theme-aware canvas card textures, orbit/zoom/reset/play, isometric SVG fallback, reduced-motion support.
- Brand: strata mark and logo kit in `site/public/logo/strata/`; pine-black/emerald dark and warm-paper light themes.
- Wiring: `site:*` tasks in `Taskfile.yml`, `check-site.yml` and `deploy-site.yml`, `site/README.md`, AGENTS.md/README.md updates and `.gitignore` cleanup.

## Verification

- `pnpm lint` (Biome + Stylelint) clean.
- `pnpm build` prerenders all 7 routes and hashes the CSP.
- `pnpm verify` passes axe (dark/light/mobile), overflow, smoke tests and JS-off.
- `pnpm headers` passes strict CSP, OG dimensions and font checks.
- `task ci` passes.
