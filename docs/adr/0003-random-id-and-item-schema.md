---
adr: 3
status: accepted
date: 2026-11-01
project: ralvadocket
---

# Random 6-character id and item schema

## Context

ADR-0001 names each item `<id>-<slug>.md`. The design ([portal-design.md](../../portal-design.md), §4.1) used a sequential 3-digit id (`NNN`). Two problems:

1. `archive/` never empties and the id always goes up. With 3 digits, an active repo runs out of numbers within a few years.
2. Two branches that create items at the same time take the same number. The merge leaves duplicate ids, and the `blocked_by` entries that point to that number become ambiguous. Assigning the id also requires scanning the maximum across the four folders and serializing with a lock.

## Options considered

- **Sequential 3 digits** (original design): runs out, and conflicts between branches.
- **Sequential 4 or 5 digits**: solves capacity, but not the branch conflict or the maximum scan.
- **Random 6-character base32** (chosen): 32⁶, about a thousand million combinations. With thousands of items, the collision probability is negligible. There is no maximum to compute. Creation order comes from git.

## Decision

1. **Id:** random 6-character prefix, base32 alphabet (Crockford) in lowercase: digits `0-9` and letters `a-z` without `i`, `l`, `o`, `u`. Pattern: `[0-9a-hjkmnp-tv-z]{6}`. Example: `k7f3qz`.
2. **File name:** `<id>-<slug>.md`. The id is not repeated in the frontmatter.
3. **Generation:** random, with `crypto/rand`. If the file already exists, another id is generated. A branch conflict is detected by `rdk check` as `ErrDuplicateID`.
4. **References:** `<id>` within the same project; `<project>#<id>` across projects.
5. **Item schema** (frontmatter):

   | Field | Type | Required | Rule |
   |---|---|---|---|
   | `title` | string | yes | — |
   | `priority` | `p0` \| `p1` \| `p2` \| `p3` | yes | — |
   | `section` | string | yes | must be in `sections` of `project.md` |
   | `topics` | list of strings | no | — |
   | `blocked_by` | list of `<id>` or `<project>#<id>` | no | each reference must exist |
   | `related` | list of `<project>#<id>` | no | — |
   | `resolution` | `dropped` | no | only in `archive/`, and only if dropped |

   Forbidden: `status` (the folder says it) and any date (they come from git).

6. **`project.md` schema:** `slug`, `name`, and `sections` (a non-empty list), all required. The body is free.

How the frontmatter is parsed is not part of this ADR.

## Consequences

- The id carries no order. Creation order is read from git, like `created_at`.
- Ids are less convenient to type than a short number. The portal and `rdk` display them together with the slug.
- A branch conflict is very rare, and `rdk check` catches it if it happens.
- The `NNN` from the design is replaced. The design and plan examples were updated in the same change.
- Changing the alphabet, the length, or the schema requires a new ADR that replaces this one (`supersedes`).
