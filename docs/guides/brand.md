---
status: active
project: ralvabacklog
date: 2026-12-29
related: [guides/rbg.md]
---

# The rbg brand mark

The site uses the **Stategrid** mark (Proposal D). This guide keeps the intent of
that choice and the proposals behind it, so the mark is not redrawn by guessing
at shapes.

## Stategrid (Proposal D)

Stategrid turns rbg's literal four-folder data model (`pending/`, `active/`,
`done/`, `archive/`) into a 2×2 architectural glyph read left-to-right,
top-to-bottom. Each quadrant uses a distinct geometric weight and silhouette so
every state stays legible in monochrome without relying on color.

- **Top-left (`pending/`):** an open hollow square — queued work waiting to be
  picked up.
- **Top-right (`active/`):** a full-weight solid accent block with a top-right
  chamfer — the single active Markdown file currently in focus.
- **Bottom-left (`done/`):** two stacked solid bars — completed, settled items.
- **Bottom-right (`archive/`):** a quiet, receded bottom-right corner bracket —
  long-term storage tucked out of the way.

Source: `site/src/components/BrandMark.tsx`; SVG kit in
`site/public/logo/stategrid/`; favicon in `site/public/favicon.svg`.

## Other built proposals

- **Strata Shift (Proposal A):** the lowest-friction upgrade to the existing
  Strata baseline. Removes polygon overlap and pulls the solid middle slab
  `+3.5px` right to show an item moving into `active/`.
- **Slashlane (Proposal B):** built around POSIX filesystem path syntax
  (`pending/`, `active/`, `done/`), abstracting `/█/` into pure 14°-slanted solid
  polygons for maximum legibility at 16px.
- **Atomic Shift (Proposal C):** built around atomic `rename(2)` and
  single-source-of-truth discipline — two open corner brackets (source and
  destination folders) framing one immutable chamfered Markdown file.

## Discarded concepts

- **Keyway / Dual-Read (CLI + MCP bridge):** meant to show two opposing rails
  (human CLI and agent MCP) clamping one shared, validated write-path spine.
  Discarded because at 16px it collapsed into a generic code-bracket look
  (`[ | ]`).
- **Base32 Stamp (6-character IDs):** meant to represent rbg's random 6-character
  base32 item IDs as a 3×2 six-cell stamp. Discarded because a six-square grid
  reads like a generic app-launcher icon and breaks down faster at small sizes
  than Stategrid's 2×2 matrix.
