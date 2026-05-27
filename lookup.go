package main

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/doc"
	"go/format"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/tools/go/packages"
)

// SymbolInfo holds the resolved data for a single Go symbol.
type SymbolInfo struct {
	Symbol        string
	Location      string
	Category      string
	Signature     string
	Documentation string
	Source        string
}

// findModuleDir walks up from start until it finds a directory containing go.mod.
func findModuleDir(start string) (string, error) {
	dir, err := filepath.Abs(start)
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("no go.mod found in %s or any parent directory", start)
		}
		dir = parent
	}
}

// resolveSymbol resolves a symbol address (e.g. "http.Server") to one or more
// SymbolInfo values. Ambiguity is only reported when multiple packages share the
// same package name AND each contains the requested symbol.
func resolveSymbol(moduleDir, query string) ([]*SymbolInfo, error) {
	parts := strings.SplitN(query, ".", 2)
	if len(parts) != 2 {
		return nil, fmt.Errorf("invalid symbol address %q: expected <package>.<Symbol>", query)
	}
	pkgName, symbolName := parts[0], parts[1]

	index, err := buildPackageIndex(moduleDir)
	if err != nil {
		return nil, fmt.Errorf("building package index: %w", err)
	}

	importPaths, ok := index[pkgName]
	if !ok {
		return nil, fmt.Errorf("no package named %q found in this module or its dependencies", pkgName)
	}

	var results []*SymbolInfo
	for _, importPath := range importPaths {
		info, err := lookupSymbol(moduleDir, importPath, symbolName)
		if err != nil || info == nil {
			continue
		}
		results = append(results, info)
	}

	if len(results) == 0 {
		return nil, fmt.Errorf("symbol %q not found in package %q", symbolName, pkgName)
	}
	if len(results) > 1 {
		var paths []string
		for _, r := range results {
			paths = append(paths, "  - "+r.Symbol)
		}
		return nil, fmt.Errorf(
			"ambiguous: %q exists in multiple packages named %q:\n%s\nuse the full import path to disambiguate",
			symbolName, pkgName, strings.Join(paths, "\n"),
		)
	}

	return results, nil
}

// buildPackageIndex loads all packages available to the module and returns a
// map from package name to slice of import paths.
func buildPackageIndex(moduleDir string) (map[string][]string, error) {
	cfg := &packages.Config{
		Mode: packages.NeedName,
		Dir:  moduleDir,
	}
	pkgs, err := packages.Load(cfg, "std", "all")
	if err != nil {
		return nil, err
	}

	index := make(map[string][]string)
	for _, pkg := range pkgs {
		if pkg.Name == "" || strings.HasSuffix(pkg.PkgPath, "_test") {
			continue
		}
		index[pkg.Name] = append(index[pkg.Name], pkg.PkgPath)
	}
	return index, nil
}

// lookupSymbol loads a package by import path and searches for symbolName.
// Returns nil (no error) when the symbol simply isn't present in the package.
func lookupSymbol(moduleDir, importPath, symbolName string) (*SymbolInfo, error) {
	fset := token.NewFileSet()
	cfg := &packages.Config{
		Mode: packages.NeedName | packages.NeedFiles | packages.NeedSyntax,
		Dir:  moduleDir,
		Fset: fset,
	}
	pkgs, err := packages.Load(cfg, importPath)
	if err != nil {
		return nil, fmt.Errorf("loading package %s: %w", importPath, err)
	}
	if len(pkgs) == 0 || len(pkgs[0].Syntax) == 0 {
		return nil, nil
	}
	pkg := pkgs[0]

	docPkg, err := doc.NewFromFiles(fset, pkg.Syntax, importPath)
	if err != nil {
		return nil, fmt.Errorf("extracting docs from %s: %w", importPath, err)
	}

	return findInDoc(docPkg, symbolName, importPath, fset)
}

// findInDoc searches a doc.Package for a symbol by name.
func findInDoc(docPkg *doc.Package, symbolName, importPath string, fset *token.FileSet) (*SymbolInfo, error) {
	for _, f := range docPkg.Funcs {
		if f.Name == symbolName {
			return infoFromFunc(f, importPath, fset)
		}
	}
	for _, t := range docPkg.Types {
		if t.Name == symbolName {
			return infoFromType(t, importPath, fset)
		}
		for _, f := range t.Funcs {
			if f.Name == symbolName {
				return infoFromFunc(f, importPath, fset)
			}
		}
		for _, m := range t.Methods {
			if m.Name == symbolName {
				return infoFromFunc(m, importPath, fset)
			}
		}
	}
	for _, v := range docPkg.Vars {
		for _, name := range v.Names {
			if name == symbolName {
				return infoFromValue(v, name, importPath, "var", fset)
			}
		}
	}
	for _, c := range docPkg.Consts {
		for _, name := range c.Names {
			if name == symbolName {
				return infoFromValue(c, name, importPath, "const", fset)
			}
		}
	}
	return nil, nil
}

func nodeSource(fset *token.FileSet, node ast.Node) (string, error) {
	var buf bytes.Buffer
	if err := format.Node(&buf, fset, node); err != nil {
		return "", err
	}
	return buf.String(), nil
}

// sourceFromFile re-parses the source file to get the complete declaration
// including function bodies, which go/packages strips from non-local packages.
func sourceFromFile(fset *token.FileSet, node ast.Node) (string, error) {
	startPos := fset.Position(node.Pos())
	if !startPos.IsValid() || startPos.Filename == "" {
		return "", fmt.Errorf("no source position available")
	}

	// Parse fresh to get full AST including function bodies.
	localFset := token.NewFileSet()
	astFile, err := parser.ParseFile(localFset, startPos.Filename, nil, parser.ParseComments)
	if err != nil {
		return "", err
	}

	// Match by byte offset, which is file-relative and consistent across FileSets.
	var matched ast.Node
	ast.Inspect(astFile, func(n ast.Node) bool {
		if n == nil || matched != nil {
			return false
		}
		if localFset.Position(n.Pos()).Offset == startPos.Offset {
			matched = n
			return false
		}
		return true
	})

	data, err := os.ReadFile(startPos.Filename)
	if err != nil {
		return "", err
	}
	lines := strings.Split(string(data), "\n")

	if matched != nil {
		s := localFset.Position(matched.Pos()).Line
		e := localFset.Position(matched.End()).Line
		if s >= 1 && e <= len(lines) {
			return strings.Join(lines[s-1:e], "\n"), nil
		}
	}

	// Fallback: use the (possibly truncated) original end position.
	endPos := fset.Position(node.End())
	if startPos.Line < 1 || endPos.Line > len(lines) {
		return "", fmt.Errorf("source position out of range")
	}
	return strings.Join(lines[startPos.Line-1:endPos.Line], "\n"), nil
}

func funcSignature(fset *token.FileSet, decl *ast.FuncDecl) (string, error) {
	// Clone the decl with no body to get a clean signature line.
	clone := *decl
	clone.Body = nil
	return nodeSource(fset, &clone)
}

func infoFromFunc(f *doc.Func, importPath string, fset *token.FileSet) (*SymbolInfo, error) {
	pos := fset.Position(f.Decl.Pos())
	sig, err := funcSignature(fset, f.Decl)
	if err != nil {
		return nil, err
	}
	src, err := sourceFromFile(fset, f.Decl)
	if err != nil {
		// Fall back to AST formatting if file read fails.
		src, err = nodeSource(fset, f.Decl)
		if err != nil {
			return nil, err
		}
	}
	return &SymbolInfo{
		Symbol:        importPath + "." + f.Name,
		Location:      fmt.Sprintf("%s:%d", pos.Filename, pos.Line),
		Category:      "func",
		Signature:     sig,
		Documentation: strings.TrimSpace(f.Doc),
		Source:        src,
	}, nil
}

func infoFromType(t *doc.Type, importPath string, fset *token.FileSet) (*SymbolInfo, error) {
	pos := fset.Position(t.Decl.Pos())

	category := "type"
	sigSuffix := ""
	if len(t.Decl.Specs) > 0 {
		if ts, ok := t.Decl.Specs[0].(*ast.TypeSpec); ok {
			switch ts.Type.(type) {
			case *ast.StructType:
				category = "struct"
				sigSuffix = " struct"
			case *ast.InterfaceType:
				category = "interface"
				sigSuffix = " interface"
			case *ast.FuncType:
				category = "func_type"
			}
		}
	}

	src, err := sourceFromFile(fset, t.Decl)
	if err != nil {
		src, err = nodeSource(fset, t.Decl)
		if err != nil {
			return nil, err
		}
	}
	return &SymbolInfo{
		Symbol:        importPath + "." + t.Name,
		Location:      fmt.Sprintf("%s:%d", pos.Filename, pos.Line),
		Category:      category,
		Signature:     "type " + t.Name + sigSuffix,
		Documentation: strings.TrimSpace(t.Doc),
		Source:        src,
	}, nil
}

func infoFromValue(v *doc.Value, name, importPath, category string, fset *token.FileSet) (*SymbolInfo, error) {
	pos := fset.Position(v.Decl.Pos())
	src, err := sourceFromFile(fset, v.Decl)
	if err != nil {
		src, err = nodeSource(fset, v.Decl)
		if err != nil {
			return nil, err
		}
	}
	sig := strings.SplitN(src, "\n", 2)[0]
	return &SymbolInfo{
		Symbol:        importPath + "." + name,
		Location:      fmt.Sprintf("%s:%d", pos.Filename, pos.Line),
		Category:      category,
		Signature:     sig,
		Documentation: strings.TrimSpace(v.Doc),
		Source:        src,
	}, nil
}
