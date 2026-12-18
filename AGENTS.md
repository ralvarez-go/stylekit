# stylekit — agent guide

The house Go style as a test gate: no anonymous structs, no `const` inside a
function, every function body multiline, and no enum literal that already has a
constant. One small package over `go/types`, so an app's gate is a five-line test
and needs no CI wiring beyond `go test`.

## Commands

- Test: `task test` (race) / `task test:fast` (no race) / `task test:unit` (no containers)
- Lint/fmt: `task lint`, `task fmt`; tidy: `task tidy`
- Resolve from an empty cache: `task deps:check`
- Tag a release: `task tag VERSION=x.y.z`
- `task scan:deps` — osv-scanner over every lockfile, all ecosystems (advisory; needs network).

## Conventions

- **Two exported entry points.** `Check(root)` for the absolute rules and
  `Run(Options)` when a repo needs the baseline or the tests; plus `Violation`
  and the `Rules` string. Keep the surface this small.
- **Skip what is not hand-written.** Generated files (a `DO NOT EDIT` header,
  `*.gen.go`, `*.pb.go`, `mock_*`, `zz_generated*`) and
  `vendor/`/`node_modules`/`testdata` are exempt. `_test.go` is exempt from the
  shape rules, and from the literal rule unless `Options.IncludeTests` is set.
- **The shape rules parse; the literal rule type-checks.** `go/packages` with
  `NeedTypes`/`NeedTypesInfo` is what makes the literal rule quiet about SQL
  identifiers, tags, flag names and log keys, so it is worth the `go list` the
  gate already pays for.
- **A literal rule needs an escape.** `//stylekit:allow <reason>` per line, and a
  `<module>/.stylekit-baseline` file for a repo adopting it with history.
- Every exported identifier is documented; tests use a temp module, not a real
  repo.

## Consumers

An app adds a `backend/internal/stylecheck/stylecheck_test.go` that calls
`Check("../..")` and fails on any violation, reused by its `task lint:style`.
