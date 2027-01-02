# Documentation

Index and conventions for `docs/`. One folder per document type.

| Folder | Contains |
|---|---|
| `guides/` | Current procedures |
| `backlog/` | This repository's backlog, one file per item, managed with `rbg` |
| `templates/` | Templates for new documents |

## Index

- Guide: [Running CI locally](guides/ci-local.md)
- Guide: [Using the rbg CLI](guides/rbg.md)
- Guide: [The rbg MCP server](guides/rbg-mcp.md)
- Guide: [Generic pre- and post-mutation hooks](guides/hooks.md)
- Guide: [The rbg brand mark](guides/brand.md)

## Rules

- Frontmatter on every document, except this README.
- Relative links.
- Validate with `task docs:lint`.

## Diagrams

Three surfaces, one diagram per surface. A diagram that belongs to a doc page is an
inline fenced Mermaid block (GitHub renders fences in place); a diagram browsed on its
own is a `.mmd` file (GitHub renders `.mmd` file views natively); a complex layout is a
`.d2` source rendered to `.svg` and committed. Commit source and rendered `.svg`
together; edit the source, never the SVG; never gitignore the `.svg`. Render with
`task docs:diagrams` (d2 required; mmdc optional for local `.mmd` exports). Sources
live under `docs/diagrams/`; group into domain subfolders as they grow. Conventions:
the d2-architect skill.
