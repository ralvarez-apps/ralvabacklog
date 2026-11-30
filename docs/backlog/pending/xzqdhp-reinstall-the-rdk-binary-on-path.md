---
title: Reinstall the rdk binary on PATH
priority: p2
section: autobacklog
topics:
    - tooling
related:
    - autobacklog#md9ecp
---
`rdk` on `PATH` resolves to the mise go-install build at
`$MISE/installs/go-go-ralva-dev-autobacklog-cmd-rdk/dcdeb3a.../bin/rdk`, which predates the shared
CLI scaffold: `rdk --version` exits 2 and prints nothing, so the binary cannot say which build it is
and the MCP server and the systemd unit would run that stale build.

Rebuild from `main` (`task install`; `go env GOBIN` is the mise Go bin) or repoint the mise pin.
Done when `rdk --version` prints the module version and the short revision and exits 0.
