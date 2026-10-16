# stylekit

House Go style as a build gate. `stylekit.Check(root)` walks a module's
hand-written Go — tests and generated files excluded — and reports every
**anonymous struct**, **`const` declared inside a function**, and **one-line
function body**. An app runs it from a test, so the gate rides whatever already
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
- **Function bodies are always multiline**, even a one-statement `return`.

Exempt: `_test.go`, generated files (`*.gen.go`, `*.pb.go`, a `DO NOT EDIT`
header, `mock_*`, `zz_generated*`) and `vendor/` / `node_modules/` / `testdata`.

See [AGENTS.md](AGENTS.md) for conventions and commands.
