package stylekit_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"go.ralva.dev/stylekit"
)

// enumSource is a module with a typed string set, a field of that type, and one
// literal the type already has a constant for.
const enumSource = `package kinds

type Kind string

const (
	KindAlpha Kind = "alpha"
	KindBeta      = "beta"
)

type Row struct {
	Kind Kind
	Name string
}

var Named = Row{Kind: "alpha", Name: "alpha"}
`

// TestCheckFlagsLiteralDuplicatingTypedConst covers the fourth rule: a literal
// typed as an enum whose value a constant already carries is flagged, and a
// plain string with the same value is not.
func TestCheckFlagsLiteralDuplicatingTypedConst(t *testing.T) {
	t.Parallel()

	dir := newModule(t)
	writeFile(t, dir, "kinds.go", enumSource)

	violations, err := stylekit.Check(dir)
	if err != nil {
		t.Fatalf("check: %v", err)
	}
	if len(violations) != 1 {
		t.Fatalf("violations = %d, want 1: %v", len(violations), violations)
	}
	if violations[0].Value != "alpha" || !strings.Contains(violations[0].Kind, "KindAlpha") {
		t.Errorf("violation = %q, want the alpha constant named", violations[0].Kind)
	}
}

// TestRunIncludesTests confirms the fixture sweep is opt-in and covers a test's
// own literals when it is on.
func TestRunIncludesTests(t *testing.T) {
	t.Parallel()

	dir := newModule(t)
	writeFile(t, dir, "kinds.go", enumSource)
	writeFile(t, dir, "use_test.go", `package kinds_test

import kinds "example.com/mod"

var tool = kinds.Kind("beta")
`)

	off, err := stylekit.Check(dir)
	if err != nil {
		t.Fatalf("check: %v", err)
	}
	if len(off) != 1 {
		t.Fatalf("violations without tests = %d, want 1: %v", len(off), off)
	}

	on, err := stylekit.Run(stylekit.Options{Root: dir, IncludeTests: true})
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if len(on) != 2 {
		t.Fatalf("violations with tests = %d, want 2: %v", len(on), on)
	}
}

// TestCheckIgnoresPlainStringsAndDeclarations asserts the rule stays quiet where
// the literal is not the enum: a struct tag, a constant's own value, a plain
// string, and a line carrying the allow directive.
func TestCheckIgnoresPlainStringsAndDeclarations(t *testing.T) {
	t.Parallel()

	dir := newModule(t)
	writeFile(t, dir, "kinds.go", `package kinds

type Kind string

const (
	KindAlpha Kind = "alpha"

	errKey = "alpha"
)

type row struct {
	Kind string `+"`"+`json:"alpha"`+"`"+`
}

var plain string = "alpha"

//stylekit:allow alpha is an external word here
var allowed Kind = "alpha"

var inline Kind = "alpha" //stylekit:allow the same word, different vocabulary
`)

	violations, err := stylekit.Check(dir)
	if err != nil {
		t.Fatalf("check: %v", err)
	}
	if len(violations) != 0 {
		t.Fatalf("violations = %d, want 0: %v", len(violations), violations)
	}
}

// TestRunBaselineFreezesAndCatchesNew covers adoption: Update writes the current
// findings, the next run reports nothing, and a newly added duplicate fails.
func TestRunBaselineFreezesAndCatchesNew(t *testing.T) {
	t.Parallel()

	dir := newModule(t)
	baseline := filepath.Join(dir, ".stylekit-baseline")
	writeFile(t, dir, "kinds.go", `package kinds

type Kind string

const KindAlpha Kind = "alpha"

var first Kind = "alpha"
`)

	if _, err := stylekit.Run(stylekit.Options{Root: dir, Baseline: baseline, Update: true}); err != nil {
		t.Fatalf("update baseline: %v", err)
	}

	if _, err := os.Stat(baseline); err != nil {
		t.Fatalf("baseline not written: %v", err)
	}

	clean, err := stylekit.Run(stylekit.Options{Root: dir, Baseline: baseline})
	if err != nil {
		t.Fatalf("run with baseline: %v", err)
	}
	if len(clean) != 0 {
		t.Fatalf("violations with baseline = %d, want 0: %v", len(clean), clean)
	}

	writeFile(t, dir, "other.go", `package kinds

var second Kind = "alpha"
`)

	after, err := stylekit.Run(stylekit.Options{Root: dir, Baseline: baseline})
	if err != nil {
		t.Fatalf("run with baseline: %v", err)
	}
	if len(after) != 1 || after[0].File != "other.go" {
		t.Fatalf("violations after a new duplicate = %v, want one in other.go", after)
	}
}

// newModule creates an empty Go module in a temp directory.
func newModule(t *testing.T) string {
	t.Helper()

	dir := t.TempDir()
	writeFile(t, dir, "go.mod", "module example.com/mod\n\ngo 1.27\n")

	return dir
}
