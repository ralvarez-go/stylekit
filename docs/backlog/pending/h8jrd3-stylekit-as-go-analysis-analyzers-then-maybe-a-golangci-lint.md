---
title: stylekit as go/analysis analyzers, then maybe a golangci-lint module plugin
priority: p2
section: stylekit
topics:
    - tooling
    - backend
---
golangci-lint v2 can host stylekit through its **module plugin** system, and the answers say it is worth it only
after one refactor. Today `Run` calls `packages.Load("./...")` itself; a plugin is handed one `*analysis.Pass` per
package by golangci, so a nested load is O(packages²) and duplicates work the linter already did.

What the plugin needs (three methods, registered in `init()`): `register.Plugin("stylekit", New)`,
`New(settings any) (register.LinterPlugin, error)` decoding settings with `register.DecodeSettings`, `BuildAnalyzers()
([]*analysis.Analyzer, error)`, and `GetLoadMode() string` returning `register.LoadModeTypesInfo` (the enum rule reads
`pass.TypesInfo`). Built by `golangci-lint custom` from a per-repo `.custom-gcl.yml` (`version: v2.14.0` plus the plugin
module and version), enabled under `linters.settings.custom.stylekit{type: module}`.

What stylekit must change first:

- **Facts instead of the module-wide map.** The enum sets are per package; export them as an `analysis.Fact`
  (`FactTypes`, `pass.ExportPackageFact`) and read a literal's type package with `pass.ImportPackageFact`. That is the
  idiomatic cross-package mechanism and it also makes the rule correct for enums declared in a dependency.
- **Drop `Baseline` in the plugin path.** golangci owns exclusions (`issues.exclude-rules`, `//nolint:stylekit`); a
  second exclusion language is a defect. `Options.IncludeTests` becomes `run.tests`, not a setting.
- **Tests move to `analysistest`** with `testdata/src/...` goldens — the standard analyzer harness, better than the
  temp-module tests either way.
- **Rule functions are already split** (`inspectShape`, `inspectEnumLiterals` take AST + types.Info), so the analyzers
  are thin wrappers and `Check`/`Run` keep working for repos whose gate is `go test`.

Traps: the custom binary is a build artifact per repo (rebuild when either golangci-lint or stylekit moves, so both are
pinned together), a plugin compiles against golangci's own packages so its major must match the binary's, `nolintlint`
needs the linter name, and `--fix` only works when the analyzer emits `SuggestedFixes` (worth adding: rewrite the
literal to `pkg.Const`).

**Decision taken: refactor to analyzers now, ship the custom binary only if "one command" is worth the artifact.**
The refactor pays for itself (analysistest goldens, `go vet -vettool`), and the six apps already gate on `go test`.
If it lands, the analyzer package is `go.ralva.dev/stylekit/lint` and the plugin wrapper is ~50 lines.

Moved from ralvafi#t2p23d.
