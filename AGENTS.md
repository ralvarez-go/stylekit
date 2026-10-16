# stylekit — agent guide

The house Go style as a test gate: no anonymous structs, no `const` inside a
function, and every function body multiline. It is one small package over
`go/parser`, so an app's gate is a five-line test and needs no CI wiring beyond
`go test`.

## Commands

- Test: `task test` / `task test:short`
- Lint/fmt: `task lint`, `task fmt`; tidy: `task tidy`
- Resolve from an empty cache: `task deps:check`
- Tag a release: `task tag VERSION=x.y.z`

## Conventions

- **One exported entry point.** `Check(root) ([]Violation, error)` plus the
  `Violation` type and the `Rules` string. Keep the surface this small; the
  gate's value is that it is boring and stable.
- **Skip what is not hand-written.** `_test.go`, generated files (a `DO NOT
  EDIT` header, `*.gen.go`, `*.pb.go`, `mock_*`, `zz_generated*`) and
  `vendor/`/`node_modules/`/`testdata` are exempt, so table tests keep their
  idioms.
- **Parse, never type-check.** `go/parser` only; the checker runs on any module
  without building it.
- Every exported identifier is documented; tests use a temp module, not a real
  repo.

## Consumers

An app adds a `backend/internal/stylecheck/stylecheck_test.go` that calls
`Check("../..")` and fails on any violation, reused by its `task lint:style`.
