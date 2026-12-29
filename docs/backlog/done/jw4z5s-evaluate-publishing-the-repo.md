---
title: Evaluate publishing the repo
priority: p3
section: ralvabacklog
topics:
    - oss
---
It holds no client data, so it could be shared. Check the license of the dependencies, strip anything personal from the history, and decide.

Done when the decision is recorded.

Origin: `docs/designs/2026-11-04-ralvadocket-unification.md` in `ralvarez-apps/autoreports` (the unification design), plus the master plan `docs/plans/2026-11-04-ralvadocket-split-plan.md` there.

**2026-11-21: unblocked.** `exxx3f` has no item file in this backlog, so the old blocker is
stale; the decision is open.

**2026-11-30: what the decision needs.** Publishing is a checklist and a yes/no, not a code change:

1. Licenses of the direct and indirect dependencies, and of `go.ralva.dev/ralvadocket/client`, which the
   public module would then require.
2. History scan: personal paths, tokens, the `~/.config/rdk/portal-token` examples, and anything from the
   ralvadocket split that named internal hosts.
3. Whether `docs/backlog/`, `docs/adr/` and `docs/reviews/` stay in the public history: they name internal
   repos, machines and people.
4. GitHub visibility is effectively irreversible once forks exist.

The tag `v0.1.0` means the module path is already published; this item is about the repo behind it.

**2026-12-28: readiness review (scan).** Two layers: the tool (`backlog/`, `gitdates/`, `internal/`, `cmd/`,
`contracts/`) is clean and its deps are public; the tracker and history docs are the blocker.

- Deps clean at HEAD: only `go.ralva.dev/lib/*` (the public `lib` repo) plus OSS; the `ralvadocket/client`
  dep is gone. But the published `v0.1.0` tag still says `module go.ralva.dev/autobacklog` and requires
  `go.ralva.dev/ralvadocket/client v0.1.0`.
- No LICENSE file yet (blocker; every other public repo has one).
- No real secret values: `RBG_PORTAL_TOKEN` is the env-var name, `test@example.invalid` is a fixture, and the
  portal-token mentions are doc references to the token path, not leaked credentials.
- `docs/backlog/` (52 items), `docs/adr/` and `docs/reviews/` name employer repos (`automation-labs-*`,
  `ralvarez-studio`, `busbar`), internal machines and people — pending `whfkvz` enumerates employer repo
  paths and git states. This is what must not go public as-is.
- Code refs to scrub if published: `backlog/migrate_test.go` fixtures (`finance-platform-bus`,
  `ralvadocket`), `.github/workflows/ci.yml` comment (`finance-platform`), contract `$id` URIs
  (`ralvarez.dev/autobacklog`); README/AGENTS/CHANGELOG are woven with `ralvadocket`/`rdk`/`autobacklog`.

Decision still open. Recommended path if published: release the tool stripped of `docs/backlog/`, `docs/adr/`
and `docs/reviews/` and the ecosystem references, add a LICENSE, and reconcile the `v0.1.0` tag; otherwise
keep private. Visibility is irreversible once forks exist.

**2026-12-29: working-tree prep done (uncommitted).** Moved the `ralvadocket` items (pending `a9nmsa`, `b5j9f5`,
`bk9gd2`; 25 done items; archived `v7mrcx`) and ADRs 0011-0013 (now 0028-0030 there) to `ralvadocket`, and
`whfkvz` to `ralvaskills`. Added an MIT `LICENSE`; removed `.github/actions/private-go-modules`, the `.rsk/`
manifest, `.agents/mcp_config.json`, `portal-design.md`, `docs/adr/`, `docs/reviews/`; scrubbed README, AGENTS,
CHANGELOG, guides, test fixtures, comments and the schema `$id` URIs to `ralvarez.dev/ralvabacklog`. `task ci`
passes. Still to do: review remaining `docs/backlog/` items for private references, decide whether
`docs/backlog/` ships, rewrite git history (docs, tags, names), reconcile the `v0.1.0` tag, commit/push and flip
visibility.

**2026-12-29: decision made — publish.** The repo goes public under MIT once the remaining steps land
(tracked in `ralvabacklog#a3tkng`), with the remaining `docs/backlog/` items reviewed first.
