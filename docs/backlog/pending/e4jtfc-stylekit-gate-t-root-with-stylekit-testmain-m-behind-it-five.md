---
title: '**`stylekit.Gate(t, root)`**, with `stylekit.TestMain(m)` behind it'
priority: p2
section: stylekit
topics:
    - stylekit
---

five repos (finance, identity-service, notifier-service, ralvagym, repuestos-edge-insiders) carry an identical `internal/stylecheck` package of about fifty lines that calls `stylekit.Check("../..")`, joins the violations and fails. One helper removes all five and makes the message consistent. Then add the gate to the kits themselves: none of the 30 runs `stylekit` today, which is why the gate only exists in the apps

**2026-12-17: the kit side is in.** `stylekit.Gate(tb, root)` and `stylekit.TestMain(m, root)` exist with a test; `task check` is green. Still open until the consumer copies are deleted.
