# Changelog

## [Unreleased]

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
