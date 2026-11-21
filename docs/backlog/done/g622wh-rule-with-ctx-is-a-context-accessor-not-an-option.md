---
title: 'Rule: With*(ctx) is a context accessor, not an option'
priority: p3
section: stylekit
---
Ninety package-level functions are `WithX(ctx context.Context, ...) context.Context`, and the same `With*` prefix names functional options (`WithClock`, `WithLogger`, `WithApplication`, `WithRevocation`). One prefix, two meanings: `WithActor` and `WithAuditor` look alike and are different kinds of thing.

Add a go/types rule: a package-level func whose first parameter is `context.Context` and whose first result is `context.Context`, named `With*`, is reported. The fix is `ContextWith*` (the stdlib shape) or a package-local name. Shrink-only baseline, like the enum literal rule.

Exit: the rule lands with `analysistest` goldens; each app is on the baseline; the renames are tracked in their own repos.

### Closed 2026-11-21
The rule shipped in v0.5.0 (`stylekit` reports a package-level `WithX` that takes and returns a
`context.Context`; a method and a real option are left alone), and `Rules` names it in v0.5.1.
`ralvafi` renamed its four accessors (`2371d8aa`) and pins the gate. `ralvapass` (`cprp1x`) and
`autoreports` (`2b06rv`) carry the rename as their own item.
