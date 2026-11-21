# stylekit

House Go style as a build gate. `stylekit.Check(root)` walks a module's
hand-written Go and reports every **anonymous struct**, **`const` declared
inside a function**, **one-line function body**, and **enum literal that already
has a constant**. An app runs it from a test, so the gate rides whatever already
runs `go test` (local `task test`, CI, `go test ./...`).

```go
func TestNoStyleViolations(t *testing.T) {
    violations, err := stylekit.Check("../..") // the module root
    if err != nil {
        t.Fatalf("scan: %v", err)
    }
    for _, v := range violations {
        t.Errorf("%s", v) // "file:line: kind"
    }
}
```

## Rules

- **No anonymous structs.** Name them — local when the use is single, at package
  scope when it is data. Empty `struct{}` (a set) is fine.
- **No `const` inside a function.** Hoist it to package scope.
- **A context accessor is `ContextWithX`, not `WithX`.** `With` is the option prefix in this house, so
  one identifier would mean two things; a package-level func that takes and returns a
  `context.Context` must use the stdlib shape.
- **Function bodies are always multiline**, even a one-statement `return`.
- **No enum literal that has a constant.** A string literal whose static type is
  a named string type, carrying a value one of that type's constants already
  carries, names the constant instead:

  ```go
  type Kind string

  const KindAlpha Kind = "alpha"

  var k Kind = "alpha"   // violation: use KindAlpha
  var s string = "alpha" // fine: a plain string is not the enum
  ```

  The rule is type-aware (`go/types`), so a SQL identifier, a struct tag, a CLI
  flag name or a log key that happens to spell an enum value is not reported.
  Every constant of the group should carry the type; a group whose first
  constant is typed is followed through its untyped members too, because Go
  leaves `const ( A Kind = "a"; B = "b" )`'s `B` untyped.

Exempt: generated files (`*.gen.go`, `*.pb.go`, a `DO NOT EDIT` header, `mock_*`,
`zz_generated*`) and `vendor/` / `node_modules/` / `testdata`. `_test.go` is
exempt from the first three rules and from the fourth unless
`Options.IncludeTests` is set.

## Adopting the literal rule in a repository with history

`Run` takes a baseline, so a repo can turn the rule on at its current state and
fail only on a new duplicate:

```go
violations, err := stylekit.Run(stylekit.Options{
    Root:     "../..",
    Baseline: "../../.stylekit-baseline",
})
```

Write the baseline once with `Update: true`, commit it, and delete entries as the
duplicates are burned down. A one-off escape for a word that is not the enum is a
`//stylekit:allow <reason>` comment on the line (or the line above).

See [AGENTS.md](AGENTS.md) for conventions and commands.
