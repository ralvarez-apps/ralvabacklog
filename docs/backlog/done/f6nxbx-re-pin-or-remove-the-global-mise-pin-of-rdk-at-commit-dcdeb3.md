---
title: Re-pin or remove the global mise pin of rdk at commit dcdeb3a
priority: p2
section: autobacklog
topics:
    - dx
---
`~/.config/mise/config.toml` pins `go:go.ralva.dev/autobacklog/cmd/rdk` at `dcdeb3a`, a commit from before the `gitdates` subtree fix. A shell where `GOBIN` is not ahead of the mise install on `PATH` runs that stale binary and hits the 20 s listing stall.

Remove the pin, or re-pin it to a pushed SHA once `main` is on GitHub. Done when `mise which rdk` and `which -a rdk` both resolve to a build with the fix.

**2026-11-21: done.** Removed the pin from `~/.config/mise/config.toml` rather than re-pinning to `ca9d61b`,
so the next commit cannot leave a stale copy behind again; the config's own comment says `mise use -g` rewrites
that block anyway. Removed the dangling install directory
(`mise/installs/go-go-ralva-dev-autobacklog-cmd-rdk/dcdeb3a…`, 17 MB) so nothing can fall back to it.

`mise which rdk` and `which -a rdk` now resolve to the `GOBIN` build (`98741fe`, the merge of the `gitdates`
subtree fix), a listing takes 0.02 s, and the mise shim still works because it resolves the same binary.
