package stylekit_test

import (
	"os"
	"path/filepath"
	"testing"

	"go.ralva.dev/stylekit"
)

// TestCheckFlagsEachRule writes one clean file and one violating file into a
// temp module and asserts that only the three breaches are reported.
func TestCheckFlagsEachRule(t *testing.T) {
	t.Parallel()

	dir := newModule(t)
	writeFile(t, dir, "clean.go", `package clean

type Named struct {
	A int
	B string
}

func F() int {
	return 1
}
`)
	writeFile(t, dir, "bad.go", `package bad

func G() {
	x := struct {
		A int
	}{}
	_ = x
}

func H() int {
	const n = 3

	return n
}

func I(x int) int { return x }
`)

	violations, err := stylekit.Check(dir)
	if err != nil {
		t.Fatalf("check: %v", err)
	}
	if len(violations) != 3 {
		t.Fatalf("violations = %d, want 3: %v", len(violations), violations)
	}
	kinds := map[string]bool{}
	for _, v := range violations {
		kinds[v.Kind] = true
		if filepath.Base(v.File) != "bad.go" {
			t.Errorf("violation in %s, want bad.go", v.File)
		}
	}
	for _, want := range []string{"anonymous struct", "const inside a function", "one-line function"} {
		if !kinds[want] {
			t.Errorf("missing violation %q", want)
		}
	}
}

// TestCheckSkipsTestsAndGenerated confirms test and generated files are exempt.
func TestCheckSkipsTestsAndGenerated(t *testing.T) {
	t.Parallel()

	dir := newModule(t)
	writeFile(t, dir, "a_test.go", "package a\n\nfunc T() { _ = struct{ X int }{} }\n")
	writeFile(t, dir, "b.gen.go", "package b\n\nfunc G() { _ = struct{ X int }{} }\n")
	writeFile(t, dir, "c.pb.go", "package c\n\nfunc P() { _ = struct{ X int }{} }\n")

	violations, err := stylekit.Check(dir)
	if err != nil {
		t.Fatalf("check: %v", err)
	}
	if len(violations) != 0 {
		t.Fatalf("violations = %d, want 0: %v", len(violations), violations)
	}
}

// writeFile writes content into dir/name.
func writeFile(t *testing.T, dir, name, content string) {
	t.Helper()

	if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
		t.Fatalf("write %s: %v", name, err)
	}
}

// TestCheckFlagsWithOnAContext asserts the context-accessor rule: a package-level
// func named WithX that takes and returns a context is reported, and the option
// prefix, the stdlib shape and a method are not.
func TestCheckFlagsWithOnAContext(t *testing.T) {
	t.Parallel()
	dir := newModule(t)
	writeFile(t, dir, "ctx.go", `package ctx

import (
	"context"
	"time"
)

func WithCaller(ctx context.Context) context.Context {
	return ctx
}

func ContextWithCaller(ctx context.Context) context.Context {
	return ctx
}

func WithClock(d time.Duration) string {
	return d.String()
}

type S struct{}

func (s S) WithCaller(ctx context.Context) context.Context {
	return ctx
}
`)
	violations, err := stylekit.Check(dir)
	if err != nil {
		t.Fatalf("check: %v", err)
	}
	if len(violations) != 1 {
		t.Fatalf("violations = %d, want 1: %v", len(violations), violations)
	}
	if violations[0].Kind != "With on a context" {
		t.Errorf("kind = %q, want %q", violations[0].Kind, "With on a context")
	}
}

// TestGatePassesACleanModule runs the gate the way a consumer's style test
// does: it must stay silent on a module with no violation.
func TestGatePassesACleanModule(t *testing.T) {
	t.Parallel()

	dir := newModule(t)
	writeFile(t, dir, "clean.go", `package clean

type Named struct {
	A int
}

func F() int {
	return 1
}
`)

	stylekit.Gate(t, dir)
}
