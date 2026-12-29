# rbg documentation & landing site

Built on the same house stack as `identity/site` and `ralvapass/site`: React 19 + TypeScript (strict) + Vite 8 + `@ralvarez-ts/tokens` + `@ralvarez-ts/ui-landing`, Tailwind v4 (`@theme` only), Biome, Stylelint, Playwright + `axe-core`, and Cloudflare Workers Static Assets — extended with **multi-route SSR prerendering** across 7 pages and an interactive Three.js backlog explorer.

## Commands

```bash
pnpm install          # needs NODE_AUTH_TOKEN (packages:read on GitHub Packages)
pnpm dev              # gen-data, then vite on :5173
pnpm build            # gen-data, tsc, vite build, prerender 7 routes, hash CSP into dist/_headers
pnpm lint             # Biome + Stylelint
pnpm verify           # Playwright + axe-core + overflow + smoke tests + JS-off check
pnpm headers          # Strict CSP hash (zero 'unsafe-inline'), cache rules, self-hosted fonts
pnpm og               # capture 1200x630 public/og.png (and copy into dist/ if built)
pnpm check            # lint + verify + headers
```

Or from the repo root: `task site:install|dev|build|lint|check|deploy`.

## Routes (prerendered into `dist/<route>/index.html`)

`/` · `/concepts` · `/quickstart` · `/cli` · `/mcp` · `/contracts` · `/changelog`

## Brand

The **Stategrid** mark maps the four backlog states to a 2×2 grid: pending open frame, active solid chamfered block, done two bars, archive corner bracket. React source: `src/components/BrandMark.tsx`; favicon: `public/favicon.svg`; SVG kit: `public/logo/stategrid/` (`mark`, `wordmark`, `lockup`, mono and favicon). The rationale, the other built proposals and the discarded concepts are in [`docs/guides/brand.md`](../docs/guides/brand.md).

## Source-counted data

`scripts/gen-data.mjs` reads `go.mod`, `git tag`, `internal/cli/cli.go`, `internal/mcp/handlers.go`, `internal/mcp/resources.go`, `contracts/schema/mcp/*.json`, `contracts/yaml/*.schema.yaml`, `docs/guides/` and this repository's own `docs/backlog/` into `src/data/generated.json` (git-ignored) before every dev/build. The 3D explorer renders those real backlog items as cards on the four state docks. If a source disappears, the build fails.

## 3D explorer

The scene in `src/components/BacklogScene.tsx` and `src/components/scene/` uses Three.js lazily (outside the entry chunk) with an isometric SVG fallback when WebGL is unavailable or JS is off. Views: **States** (four docks with real item cards and lifecycle journeys), **Modules** (cmd/cli/mcp/backlog/contracts/gitdates), **MCP** (six tools + resource), and **Git dates** (history walk, rename follow, HEAD-keyed cache). Theme changes repaint the card textures; reduced motion pauses auto-orbit and pulses.
