---
title: Re-pin or remove the global mise pin of rdk at commit dcdeb3a
priority: p2
section: autobacklog
topics:
    - dx
---
`~/.config/mise/config.toml` pins `go:go.ralva.dev/autobacklog/cmd/rdk` at `dcdeb3a`, a commit from before the `gitdates` subtree fix. A shell where `GOBIN` is not ahead of the mise install on `PATH` runs that stale binary and hits the 20 s listing stall.

Remove the pin, or re-pin it to a pushed SHA once `main` is on GitHub. Done when `mise which rdk` and `which -a rdk` both resolve to a build with the fix.
