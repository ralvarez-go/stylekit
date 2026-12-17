---
title: '**`stylekit.Gate(t, root)`**, with `stylekit.TestMain(m)` behind it'
priority: p2
section: stylekit
topics:
    - stylekit
---

five repos (finance, identity-service, notifier-service, ralvagym, repuestos-edge-insiders) carry an identical `internal/stylecheck` package of about fifty lines that calls `stylekit.Check("../..")`, joins the violations and fails. One helper removes all five and makes the message consistent. Then add the gate to the kits themselves: none of the 30 runs `stylekit` today, which is why the gate only exists in the apps

**2026-12-17: the kit side is in.** `stylekit.Gate(tb, root)` and `stylekit.TestMain(m, root)` exist with a test; `task check` is green. Still open until the consumer copies are deleted.

**2026-12-17: released and adopted.** stylekit v0.6.0 is tagged and pushed. ralvafi (`7b6cc9a`), ralvagym (`9eb04fd`), ralvapass (`2eefa5f`) and ralvaledger (`35b303c`) call `Gate` now. Remaining: ralvasend's merged `internal/repocheck` and ralvaskills' skill-script rules.
