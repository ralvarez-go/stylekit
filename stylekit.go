// Package stylekit enforces the house Go style as a build gate: no anonymous
// structs, no const declared inside a function, and every function body
// multiline. Tests and generated files are exempt. An app runs Check on its
// module root from a test, so the gate rides whatever already runs `go test`.
package stylekit

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Rules names the three rules Check enforces, for a failure message.
const Rules = "no anonymous structs, no const inside a function, multiline bodies"

// Violation is one style breach at a position.
type Violation struct {
	File string
	Kind string
	Line int
}

// String renders a violation as "file:line: kind".
func (v Violation) String() string {
	return fmt.Sprintf("%s:%d: %s", v.File, v.Line, v.Kind)
}

// Check walks root's hand-written Go (tests and generated files excluded) and
// returns every violation, sorted by file then line.
func Check(root string) ([]Violation, error) {
	var out []Violation

	fset := token.NewFileSet()

	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil //nolint:nilerr // an unreadable entry is skipped, not fatal
		}
		if d.IsDir() {
			return skipDir(d.Name())
		}
		if isGo(filepath.Base(path)) {
			appendFile(fset, root, path, &out)
		}

		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("walk %s: %w", root, err)
	}

	sort.Slice(out, func(i, j int) bool { return less(out, i, j) })

	return out, nil
}

// skipDir returns filepath.SkipDir for the directories Check never descends.
func skipDir(name string) error {
	switch name {
	case "vendor", "node_modules", "testdata", ".git":
		return filepath.SkipDir
	}

	return nil
}

// isGo reports whether base is a hand-written, non-generated Go file.
func isGo(base string) bool {
	return strings.HasSuffix(base, ".go") &&
		!strings.HasSuffix(base, "_test.go") &&
		!strings.HasSuffix(base, ".gen.go") &&
		!strings.Contains(base, ".pb.go") &&
		!strings.HasPrefix(base, "mock_") &&
		!strings.HasPrefix(base, "zz_generated")
}

// appendFile parses path and appends its violations to out. A file that cannot
// be read, is generated, or does not parse is skipped.
func appendFile(fset *token.FileSet, root, path string, out *[]Violation) {
	src, err := os.ReadFile(path)
	if err != nil || strings.Contains(string(src), "DO NOT EDIT") {
		return
	}

	f, err := parser.ParseFile(fset, path, src, parser.SkipObjectResolution)
	if err != nil {
		return
	}

	rel, err := filepath.Rel(root, path)
	if err != nil {
		rel = path
	}

	*out = append(*out, inspect(fset, f, rel)...)
}

// less orders violations by file then line.
func less(out []Violation, i, j int) bool {
	if out[i].File != out[j].File {
		return out[i].File < out[j].File
	}

	return out[i].Line < out[j].Line
}

// inspect returns the violations in one parsed file.
func inspect(fset *token.FileSet, f *ast.File, rel string) []Violation {
	var out []Violation

	named := map[*ast.StructType]bool{}

	ast.Inspect(f, func(n ast.Node) bool {
		ts, ok := n.(*ast.TypeSpec)
		if !ok {
			return true
		}
		if st, ok := ts.Type.(*ast.StructType); ok {
			named[st] = true
		}

		return true
	})

	ast.Inspect(f, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.StructType:
			if !named[x] && len(x.Fields.List) > 0 {
				out = append(out, Violation{rel, "anonymous struct", fset.Position(x.Pos()).Line})
			}
		case *ast.GenDecl:
			if x.Tok == token.CONST && fset.Position(x.Pos()).Column > 1 {
				out = append(out, Violation{rel, "const inside a function", fset.Position(x.Pos()).Line})
			}
		case *ast.FuncDecl:
			if x.Body != nil && sameLine(fset, x) {
				out = append(out, Violation{rel, "one-line function", fset.Position(x.Pos()).Line})
			}
		}

		return true
	})

	return out
}

// sameLine reports whether a function's braces are on one line.
func sameLine(fset *token.FileSet, x *ast.FuncDecl) bool {
	return fset.Position(x.Body.Lbrace).Line == fset.Position(x.Body.Rbrace).Line
}
