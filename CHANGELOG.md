# Changelog

## [0.1.0] - 2026-10-16

### Added

- `Check(root)` over `go/parser`: reports every anonymous struct (empty
  `struct{}` excepted), `const` inside a function, and one-line function body in
  a module's hand-written Go, with `Violation` and `Rules`.
