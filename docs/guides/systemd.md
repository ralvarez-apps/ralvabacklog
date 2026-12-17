---
status: active
project: ralvabacklog
date: 2026-11-21
related: [guides/rbg.md, adr/0013-rdk-reads-its-registry-from-rdk-toml.md, adr/0014-rename-to-ralvabacklog-and-rbg.md]
---

# Pushing on a timer with systemd

This timer is optional. Pushing by hand is the default: a tick walks every repo
in the registry and rebuilds each estate whether or not anything changed, which
is real CPU and network on a laptop. Install it on a machine whose job is
keeping the portal current, not on the one you are working on.

`rbg push` is idempotent, so a timer is safe: a tick with nothing new reports
`CHANGED no` and the portal stores nothing. The units in `contrib/systemd/` run
it as a user service, once on install and every 15 minutes after.

Pick one way to keep the portal current. `rbg push --watch` (see the
[CLI guide](rbg.md)) follows the files while you work; the timer below covers a
machine that is not always on, or a backlog edited from several checkouts.

## Install

```sh
mkdir -p ~/.config/systemd/user
cp contrib/systemd/rbg-push.service contrib/systemd/rbg-push.timer ~/.config/systemd/user/
systemctl --user daemon-reload
systemctl --user enable --now rbg-push.timer
systemctl --user list-timers rbg-push.timer
```

Run one push now and read what it did:

```sh
systemctl --user start rbg-push.service
journalctl --user -u rbg-push.service
```

Each run logs the table, one row per project in the registry:

```
REPO                                       PROJECT      ITEMS  CHANGED
/home/you/Dev/autobacklog                  autobacklog     29  no
```

`systemctl --user start` returns before the oneshot finishes; the journal is
where the result lands. A failed push exits with the same code as a manual run
(see [Exit codes](rbg.md#exit-codes)), and `systemctl --user status rbg-push.service`
shows it.

## What the units assume

- `ExecStart=%h/go/bin/rbg push`. Change it to the path `task install` used
  (`go env GOBIN`). `rbg --version` should be the build you expect.
- `CONFIG_FILE_rbg=%h/.config/rbg/rbg.toml`. Naming the file explicitly keeps
  the registry out of a service manager that starts with a different `XDG_CONFIG_HOME`.
  A relative `[[repos]]` path is resolved against `WorkingDirectory=%h`.
- `After=network-online.target` delays the first run until the network is up;
  `RandomizedDelaySec=30s` keeps several machines from pushing on the same tick.

## The service-account credentials

The service does not read a token from the unit file or the environment. It
loads the identity service account's client id and secret from files only your
user can read:

```sh
install -d -m 700 ~/.config/rbg
install -m 600 ~/Secrets/personal/ralvabacklog/homelab/identity-client-id ~/.config/rbg/identity-client-id
install -m 600 ~/Secrets/personal/ralvabacklog/homelab/identity-client-secret ~/.config/rbg/identity-client-secret
```

`LoadCredential=identity-client-id:%h/.config/rbg/identity-client-id` and
`LoadCredential=identity-client-secret:%h/.config/rbg/identity-client-secret`
copy them into the unit's private credentials directory, and
`RBG_IDENTITY_CLIENT_ID_FILE=%d/identity-client-id` /
`RBG_IDENTITY_CLIENT_SECRET_FILE=%d/identity-client-secret` point the loader's
`<VAR>_FILE` indirection at those copies. Nothing puts the secret in
`Environment=`, in the repository, or in the process list. The unit also sets
`RBG_IDENTITY_URL` to the identity base URL.

Rotate the service account secret in identity, rewrite
`~/.config/rbg/identity-client-secret`, and restart or wait for the next run:
`rbg` fetches a fresh access token and never stores a static portal token.

If you cannot use credentials, `EnvironmentFile=` with a mode-600 file is the
fallback, but then the secret is in the service environment for its lifetime.
