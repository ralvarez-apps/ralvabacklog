# Contracts (YAML)

Machine-readable schemas for the frontmatter of the backlog files. The rules and the reasons behind them are in [ADR-0003](../../docs/adr/0003-random-id-and-item-schema.md).

| File | Validates |
|---|---|
| `item.schema.yaml` | Frontmatter of `docs/backlog/<state>/<id>-<slug>.md` |
| `project.schema.yaml` | Frontmatter of `docs/backlog/project.md` |

They are JSON Schema (draft 2020-12) written in YAML. The schemas validate the decoded frontmatter, so they do not depend on how the parser reads the YAML.

`examples/` holds valid and invalid documents for tests. Files named `valid-*` must pass, and files named `invalid-*` must fail.

Changing a schema changes the format, so it needs an ADR first.
