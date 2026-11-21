---
title: Add a --version flag to rdk
priority: p3
section: autobacklog
topics:
    - dx
---
`rdk --version` fails with "unknown flag", so there is no way to tell which build the shim, `GOBIN` or a client runs. That is how a stale pinned binary hid behind a working one. Print the module version and the VCS revision from `debug.ReadBuildInfo`, as `cli-tool-architect` asks.
