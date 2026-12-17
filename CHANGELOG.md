# Changelog

## [Unreleased]
## [0.6.0] - 2026-12-17
### Added
- **`Gate(tb, root)`**: runs `Check` and fails the test with every violation, the shared form of
  the `internal/stylecheck` package the consumers keep copying.
- **`TestMain(m, root)`**: runs the gate before a package's tests, so a module without a style
  test still fails.

## [0.5.1] - 2026-11-21
### Changed
- `Rules` names the context-accessor rule, so a failing test says what it enforces.
## [0.5.0] - 2026-11-21
### Added
- **The context-accessor rule**: a package-level func named `WithX` whose first parameter and first
  result are `context.Context` is reported. `With` is the option prefix, so a context accessor takes
  the stdlib shape (`ContextWithX`); a method and a real option (`WithClock(…) Option`) are not
  reported.

## [0.4.0] - 2026-11-13

### Added

- **The enum-literal rule**: a string literal whose static type is a named string type, carrying a value one of that
  type's constants already carries, is reported as `file:line: enum literal "usd" in Currency, which has
  finance.CurrencyUSD`. The check is type-aware (`golang.org/x/tools/go/packages` + `go/types`), so SQL identifiers,
  struct tags, CLI flag names, log keys and the Excel vocabulary's spreadsheet words stay quiet — a plain `string`
  literal is not an enum. An explicit conversion (`T("value")`, whose operand keeps its untyped type) is covered too, and
  a const group whose first constant carries the type is followed through its untyped members, because Go leaves
  `const ( A Kind = "a"; B = "b" )`'s `B` untyped.
- `Run(Options)` with `Baseline` and `Update`: a repository adopts the rule at its current state, commits
  `.stylekit-baseline`, and fails only on a duplicate it did not already carry. `Check(root)` is `Run` with defaults, so
  every existing gate picks the rule up unchanged.
- `Options.IncludeTests` extends the literal rule to `_test.go`, where fixtures are the likeliest place to spell a value
  by hand. Off by default.
- `//stylekit:allow <reason>` silences one finding on its line (or the line above), for a word that coincides with an
  enum without meaning it.

### Changed

- The module now depends on `golang.org/x/tools` (the shape rules still parse; only the literal rule type-checks).

## [0.3.0] - 2026-11-07

### Changed
- **Breaking:** the module path is `go.ralva.dev/stylekit` (was `go.ralvarez.dev/stylekit`); every import changes. The old host keeps serving the earlier tags. Minor bump.

- The backlog is one file per item now: `docs/backlog/project.md` plus one file per item under `pending/`, `active/`, `done/` and `archive/`, with the item id in the filename. `docs-architect` 1.1.0 documents both layouts (this one and the list). Documentation only: no runtime change.

## [0.2.0] - 2026-10-31

### Changed
- **Breaking:** the module path is `go.ralvarez.dev/stylekit` (was `github.com/ralvarezdev/stylekit`); every import changes. Minor bump.

## [0.1.0] - 2026-10-16

### Added

- `Check(root)` over `go/parser`: reports every anonymous struct (empty
  `struct{}` excepted), `const` inside a function, and one-line function body in
  a module's hand-written Go, with `Violation` and `Rules`.

[Unreleased]: https://github.com/ralvarezdev/stylekit/compare/v0.1.0...HEAD
[0.1.0]: https://github.com/ralvarezdev/stylekit/releases/tag/v0.1.0
