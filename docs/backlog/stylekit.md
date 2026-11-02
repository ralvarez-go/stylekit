# stylekit backlog

Created 2026-11-01 from the [reuse audit](../../../identity/docs/reviews/2026-11-01-reuse-audit.md).

## Next

- [ ] **`stylekit.Gate(t, root)`**, with `stylekit.TestMain(m)` behind it: five repos (finance,
  identity-service, notifier-service, ralvagym, repuestos-edge-insiders) carry an identical
  `internal/stylecheck` package of about fifty lines that calls `stylekit.Check("../..")`, joins the
  violations and fails. One helper removes all five and makes the message consistent. Then add the
  gate to the kits themselves: none of the 30 runs `stylekit` today, which is why the gate only
  exists in the apps  #stylekit  P2
