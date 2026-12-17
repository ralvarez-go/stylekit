// Package stylekit enforces the house Go style as a build gate: no anonymous
// structs, no const declared inside a function, every function body multiline,
// and no string literal typed as an enum that already has a constant for its
// value. Tests and generated files are exempt from the first three; the literal
// rule reads generated enums to know the values and, on request, tests too. An
// app runs Check on its module root from a test, so the gate rides whatever
// already runs `go test`.
package stylekit

import (
	"bufio"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"

	"golang.org/x/tools/go/packages"
)

// Rules names the rules Check enforces, for a failure message.
const Rules = "no anonymous structs, no const inside a function, multiline bodies, no enum literal that has a constant, a context accessor is ContextWithX"

const (
	// allowDirective silences one finding: put `//stylekit:allow <reason>` on
	// the line or on the line above it.
	allowDirective = "stylekit:allow"

	// baselinePerm is the mode the baseline is written with: owner read/write,
	// like every other file the gate produces.
	baselinePerm = 0o600
)

// Violation is one style breach at a position.
type Violation struct {
	File string
	Kind string
	// Value is the enum literal the duplicate rule flagged, or "" for the other
	// rules. It is the key a baseline holds, so it survives a line moving.
	Value string
	Line  int
}

// Options configures Run.
type Options struct {
	// Root is the module root to walk.
	Root string
	// Baseline is the path to a baseline file, conventionally
	// .stylekit-baseline at the module root. Empty disables it.
	Baseline string
	// Update rewrites the baseline from this run and reports nothing, so a
	// repository adopts the rule at its current state and fails only on a
	// finding it did not already carry.
	Update bool
	// IncludeTests extends the enum-literal rule to _test.go files. It is off by
	// default, like the other rules, because a test suite states the same value
	// many times on purpose; a repository that has cleaned its fixtures turns it
	// on to keep them clean.
	IncludeTests bool
}

// String renders a violation as "file:line: kind".
func (v Violation) String() string {
	return fmt.Sprintf("%s:%d: %s", v.File, v.Line, v.Kind)
}

// Check walks root's hand-written Go and returns every violation, sorted by
// file then line.
func Check(root string) ([]Violation, error) {
	return Run(Options{Root: root})
}

// Gate runs Check on root and fails tb with every violation, one per line, so a
// module's style test is a single call. It is the shared form of the
// internal/stylecheck package the consumers keep copying.
func Gate(tb testing.TB, root string) {
	tb.Helper()

	violations, err := Check(root)
	if err != nil {
		tb.Fatalf("stylekit: scan %s: %v", root, err)
	}
	if len(violations) == 0 {
		return
	}

	var b strings.Builder
	for _, v := range violations {
		b.WriteString(v.String())
		b.WriteByte('\n')
	}

	tb.Fatalf("Go style violations (%s):\n%s", Rules, b.String())
}

// TestMain runs the gate on root before the package's tests and exits non-zero
// when it finds a violation, so a module fails even when no style test runs:
//
//	func TestMain(m *testing.M) { stylekit.TestMain(m, "../..") }
func TestMain(m *testing.M, root string) {
	violations, err := Check(root)
	if err != nil {
		fmt.Fprintf(os.Stderr, "stylekit: scan %s: %v\n", root, err)
		os.Exit(1)
	}
	if len(violations) > 0 {
		fmt.Fprintf(os.Stderr, "Go style violations (%s):\n", Rules)
		for _, v := range violations {
			fmt.Fprintln(os.Stderr, v.String())
		}
		os.Exit(1)
	}

	os.Exit(m.Run())
}

// Run loads the module under Options.Root and returns its new violations,
// honoring the optional baseline.
func Run(opts Options) ([]Violation, error) {
	fset := token.NewFileSet()

	pkgs, err := packages.Load(&packages.Config{
		Mode: packages.NeedName | packages.NeedFiles | packages.NeedCompiledGoFiles |
			packages.NeedSyntax | packages.NeedTypes | packages.NeedTypesInfo,
		Dir:   opts.Root,
		Fset:  fset,
		Tests: opts.IncludeTests,
	}, "./...")
	if err != nil {
		return nil, fmt.Errorf("load %s: %w", opts.Root, err)
	}

	enums := enumConstants(pkgs)

	var out []Violation

	seen := map[string]bool{}

	packages.Visit(pkgs, nil, func(p *packages.Package) {
		for i, f := range p.Syntax {
			if i >= len(p.CompiledGoFiles) {
				continue
			}

			path := p.CompiledGoFiles[i]
			rel, err := filepath.Rel(opts.Root, path)
			if err != nil {
				rel = path
			}
			base := filepath.Base(path)

			if isGenerated(base) || hasGeneratedHeader(f) {
				continue
			}

			test := strings.HasSuffix(base, "_test.go")

			local := inspect(fset, f, rel, enums, p.TypesInfo, types.RelativeTo(p.Types), test, opts.IncludeTests)
			for _, v := range local {
				key := fmt.Sprintf("%s:%d:%s", v.File, v.Line, v.Kind)
				if seen[key] {
					continue
				}
				seen[key] = true
				out = append(out, v)
			}
		}
	})

	sort.Slice(out, func(i, j int) bool { return less(out, i, j) })

	if opts.Update {
		if err := writeBaseline(opts.Baseline, out); err != nil {
			return nil, err
		}

		return nil, nil
	}

	if opts.Baseline == "" {
		return out, nil
	}

	known, err := readBaseline(opts.Baseline)
	if err != nil {
		return nil, err
	}

	return newOnly(out, known), nil
}

// hasGeneratedHeader reports whether the file's first comment carries the
// generated marker every tool writes at the top of its output.
func hasGeneratedHeader(f *ast.File) bool {
	if len(f.Comments) == 0 {
		return false
	}

	return strings.Contains(f.Comments[0].Text(), "DO NOT EDIT")
}

// isGenerated reports whether base is a machine-written Go file.
func isGenerated(base string) bool {
	return strings.HasSuffix(base, ".gen.go") ||
		strings.Contains(base, ".pb.go") ||
		strings.HasPrefix(base, "mock_") ||
		strings.HasPrefix(base, "zz_generated")
}

// less orders violations by file then line.
func less(out []Violation, i, j int) bool {
	if out[i].File != out[j].File {
		return out[i].File < out[j].File
	}

	return out[i].Line < out[j].Line
}

// inspect returns the violations in one parsed file. The shape rules skip tests;
// the enum-literal rule reads generated enums to know the values and test files
// only with includeTests.
func inspect(
	fset *token.FileSet,
	f *ast.File,
	rel string,
	enums map[string]map[string]string,
	info *types.Info,
	qual types.Qualifier,
	test, includeTests bool,
) []Violation {
	var out []Violation

	if !test {
		out = append(out, inspectShape(fset, f, rel)...)
		out = append(out, inspectWithContext(fset, f, rel, info)...)
	}

	if includeTests || !test {
		out = append(out, inspectEnumLiterals(fset, f, rel, enums, info, qual)...)
	}

	return out
}

// inspectShape returns the anonymous-struct, const-in-function and one-line-body
// violations in f.
func inspectShape(fset *token.FileSet, f *ast.File, rel string) []Violation {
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
				out = append(out, Violation{File: rel, Kind: "anonymous struct", Line: fset.Position(x.Pos()).Line})
			}
		case *ast.GenDecl:
			if x.Tok == token.CONST && fset.Position(x.Pos()).Column > 1 {
				out = append(out, Violation{
					File: rel, Kind: "const inside a function", Line: fset.Position(x.Pos()).Line,
				})
			}
		case *ast.FuncDecl:
			if x.Body != nil && sameLine(fset, x) {
				out = append(out, Violation{File: rel, Kind: "one-line function", Line: fset.Position(x.Pos()).Line})
			}
		}

		return true
	})

	return out
}

// inspectWithContext reports a package-level func that names a context value
// WithX. With is the option prefix in this house, so one identifier means two
// things; the context accessor takes the stdlib shape, ContextWithX.
func inspectWithContext(fset *token.FileSet, f *ast.File, rel string, info *types.Info) []Violation {
	var out []Violation
	for _, decl := range f.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Recv != nil || !strings.HasPrefix(fn.Name.Name, "With") {
			continue
		}
		params, results := fn.Type.Params, fn.Type.Results
		if params == nil || results == nil || len(params.List) == 0 || len(results.List) == 0 {
			continue
		}
		if !isContextType(info.TypeOf(params.List[0].Type)) || !isContextType(info.TypeOf(results.List[0].Type)) {
			continue
		}
		out = append(out, Violation{File: rel, Kind: "With on a context", Line: fset.Position(fn.Pos()).Line})
	}
	return out
}

// isContextType reports whether t is context.Context, however it was imported.
func isContextType(t types.Type) bool {
	named, ok := t.(*types.Named)
	if !ok {
		return false
	}
	obj := named.Obj()
	return obj.Pkg() != nil && obj.Pkg().Path() == "context" && obj.Name() == "Context"
}

// enumConstants maps a named string type to the constants that carry each of its
// values, across the whole module: "example.com/mod.Kind" -> {"alpha": "kinds.KindAlpha"}.
// A constant joins the set when its own type is the named string type, and also
// when it is an untyped value inside a group whose first constant carries one —
// the common `const ( A Kind = "a"; B = "b" )` spelling, where Go leaves B
// untyped. A group without a typed first constant is plain words (a log key, a
// mapstructure name) and contributes nothing.
func enumConstants(pkgs []*packages.Package) map[string]map[string]string {
	out := map[string]map[string]string{}

	packages.Visit(pkgs, nil, func(p *packages.Package) {
		if p.TypesInfo == nil {
			return
		}

		for _, f := range p.Syntax {
			for _, decl := range f.Decls {
				gd, ok := decl.(*ast.GenDecl)
				if !ok || gd.Tok != token.CONST || len(gd.Specs) == 0 {
					continue
				}

				groupKey, groupOK := constTypeKey(p.TypesInfo, gd.Specs[0])
				if !groupOK {
					continue
				}

				for _, spec := range gd.Specs {
					vs, ok := spec.(*ast.ValueSpec)
					if !ok {
						continue
					}
					for _, name := range vs.Names {
						c, ok := p.TypesInfo.Defs[name].(*types.Const)
						if !ok {
							continue
						}

						key := groupKey
						if own, ok := namedStringKey(c.Type()); ok {
							key = own
						}

						value, err := strconv.Unquote(c.Val().ExactString())
						if err != nil {
							continue
						}

						if out[key] == nil {
							out[key] = map[string]string{}
						}
						out[key][value] = p.Name + "." + c.Name()
					}
				}
			}
		}
	})

	return out
}

// constTypeKey returns the named string type a const group's first constant
// carries, which is the vocabulary the rest of the group belongs to.
func constTypeKey(info *types.Info, spec ast.Spec) (string, bool) {
	vs, ok := spec.(*ast.ValueSpec)
	if !ok || len(vs.Names) == 0 {
		return "", false
	}

	c, ok := info.Defs[vs.Names[0]].(*types.Const)
	if !ok {
		return "", false
	}

	return namedStringKey(c.Type())
}

// namedStringKey reports the type key of a named type whose underlying type is
// string, and false for anything else (including the untyped and plain string).
func namedStringKey(t types.Type) (string, bool) {
	named, ok := t.(*types.Named)
	if !ok {
		return "", false
	}

	if b, ok := named.Underlying().(*types.Basic); !ok || b.Kind() != types.String {
		return "", false
	}

	return types.TypeString(named, nil), true
}

// inspectEnumLiterals reports every string literal whose static type is a named
// string type and whose value a typed constant of that same type already
// carries, including an explicit conversion (T("value"), where the operand keeps
// its own untyped type). A literal that is merely a plain string — a SQL
// identifier, a struct tag, a flag name, a log key — has no named type and is
// never reported.
func inspectEnumLiterals(
	fset *token.FileSet,
	f *ast.File,
	rel string,
	enums map[string]map[string]string,
	info *types.Info,
	qual types.Qualifier,
) []Violation {
	if len(enums) == 0 || info == nil {
		return nil
	}

	allowed := allowLines(fset, f)

	check := func(lit *ast.BasicLit, typ types.Type) []Violation {
		named, ok := typ.(*types.Named)
		if !ok {
			return nil
		}

		typeKey := types.TypeString(named, nil)

		byValue, ok := enums[typeKey]
		if !ok {
			return nil
		}

		value, err := strconv.Unquote(lit.Value)
		if err != nil {
			return nil
		}

		constName, ok := byValue[value]
		if !ok {
			return nil
		}

		line := fset.Position(lit.Pos()).Line
		if allowed[line] || allowed[line-1] {
			return nil
		}

		return []Violation{{
			File:  rel,
			Line:  line,
			Value: value,
			Kind:  fmt.Sprintf("enum literal %q in %s, which has %s", value, types.TypeString(named, qual), constName),
		}}
	}

	var out []Violation

	ast.Inspect(f, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.GenDecl:
			if x.Tok == token.CONST {
				return false // a declaration states the value on purpose
			}
		case *ast.BasicLit:
			if x.Kind == token.STRING {
				out = append(out, check(x, info.Types[x].Type)...)
			}
		case *ast.CallExpr:
			// T("value"): a conversion leaves its operand untyped.
			if len(x.Args) != 1 {
				return true
			}
			tv, ok := info.Types[x.Fun]
			if !ok || !tv.IsType() {
				return true
			}
			lit, ok := x.Args[0].(*ast.BasicLit)
			if !ok || lit.Kind != token.STRING {
				return true
			}
			out = append(out, check(lit, info.Types[x.Fun].Type)...)
		}

		return true
	})

	return out
}

// allowLines returns the lines carrying the allow directive.
func allowLines(fset *token.FileSet, f *ast.File) map[int]bool {
	lines := map[int]bool{}

	for _, group := range f.Comments {
		for _, c := range group.List {
			if !strings.Contains(c.Text, allowDirective) {
				continue
			}
			lines[fset.Position(c.Slash).Line] = true
		}
	}

	return lines
}

// writeBaseline writes one "path<TAB>value" line per enum-literal finding, so the
// entry survives the line moving and a new duplicate in an old file still fails.
func writeBaseline(path string, violations []Violation) error {
	if path == "" {
		return nil
	}

	keys := make(map[string]bool)
	for _, v := range violations {
		if v.Value == "" {
			continue
		}
		keys[v.File+"\t"+v.Value] = true
	}

	sorted := make([]string, 0, len(keys))
	for k := range keys {
		sorted = append(sorted, k)
	}
	sort.Strings(sorted)

	var b strings.Builder
	b.WriteString("# stylekit baseline: enum literals already flagged when the rule landed.\n")
	b.WriteString("# One \"path<TAB>value\" entry per line; delete one to make that duplicate fail again.\n")

	for _, k := range sorted {
		b.WriteString(k)
		b.WriteString("\n")
	}

	if err := os.WriteFile(path, []byte(b.String()), baselinePerm); err != nil {
		return fmt.Errorf("write baseline %s: %w", path, err)
	}

	return nil
}

// readBaseline reads the "path<TAB>value" entries of path. A missing file is an
// empty baseline.
func readBaseline(path string) (map[string]bool, error) {
	known := map[string]bool{}

	f, err := os.Open(path)
	if os.IsNotExist(err) {
		return known, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read baseline %s: %w", path, err)
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		known[line] = true
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read baseline %s: %w", path, err)
	}

	return known, nil
}

// newOnly drops the enum-literal findings the baseline already carries. The other
// rules have no baseline: they are absolute, and a repository either passes them
// or does not enable the gate.
func newOnly(violations []Violation, known map[string]bool) []Violation {
	out := make([]Violation, 0, len(violations))

	for _, v := range violations {
		if v.Value != "" && known[v.File+"\t"+v.Value] {
			continue
		}
		out = append(out, v)
	}

	return out
}

// sameLine reports whether a function's braces are on one line.
func sameLine(fset *token.FileSet, x *ast.FuncDecl) bool {
	return fset.Position(x.Body.Lbrace).Line == fset.Position(x.Body.Rbrace).Line
}
