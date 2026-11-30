---
title: Default employer repos to titles-only in rdk push
priority: p2
section: autobacklog
topics:
    - push
    - privacy
---
ralvadocket ADR 0016 (accepted 2026-11-28): a repo can be marked as an employer repo in `rdk push`'s local config. An employer repo defaults to `titles-only`; any other repo defaults to `full`; an explicit `visibility` wins. The flag stays local so a push never needs the app to decide what may leave the laptop.

The Reports repo rules in ralvadocket describe the same work/personal split from the other side (Reports only covers work repos); a repo that reports count as work should carry the flag here too.

Once ralvadocket's snapshot contract carries `visibility` (ralvadocket item `q389y5`, contract first), send it with every snapshot.

Done when the config accepts the flag, the default follows it with a test per case (employer, other, explicit override), and the guide documents it.
