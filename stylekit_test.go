package stylekit_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ralvarezdev/stylekit"
)

// TestCheckFlagsEachRule writes one clean file and one violating file into a
// temp module and asserts that only the three breaches are reported.
func TestCheckFlagsEachRule(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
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

	dir := t.TempDir()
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
