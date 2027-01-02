# Architecture diagrams

Standalone Mermaid diagrams for `ralvabacklog`, rendered to committed `.svg` files offline.

| Diagram | Source | Rendered | Scope |
|---|---|---|---|
| System architecture | [architecture.mmd](architecture.mmd) | [architecture.svg](architecture.svg) | Entry points (`cmd/rbg`, `internal/cli`, `internal/mcp`), single write path (`backlog`), `internal/hooks`, `gitdates`, `contracts/`, storage, and static `site/`. |
| Mutation flow | [mutation-flow.mmd](mutation-flow.mmd) | [mutation-flow.svg](mutation-flow.svg) | Write sequence through `internal/hooks` (`RunPre`/`RunPost`), `backlog` `.lock` + atomic write/rename, and optional CLI `--commit`. |
| Item state lifecycle | [state-lifecycle.mmd](state-lifecycle.mmd) | [state-lifecycle.svg](state-lifecycle.svg) | Folder-as-state transitions enforced by `backlog/write.go` (`Start`, `Done`, `Reopen`, `Archive`, `Drop`, `Set`). |

## Regenerate

```sh
task docs:diagrams
```

Edit `.mmd` sources only, never the generated `.svg` files.
