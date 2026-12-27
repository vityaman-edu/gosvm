package ssa

import (
	"fmt"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"slices"
	"strings"

	"golang.org/x/tools/go/ssa"
	"golang.org/x/tools/go/ssa/ssautil"
)

type Package struct {
	Go      *ssa.Package
	FileSet *token.FileSet
}

type Function struct {
	Go *ssa.Function
}

func (p Package) Functions() []Function {
	var functions []Function

	for _, m := range p.Go.Members {
		function, ok := m.(*ssa.Function)
		if !ok {
			continue
		}

		name := function.Name()
		if name == "init" || strings.HasPrefix(name, "init#") {
			continue
		}

		functions = append(functions, Function{function})
	}

	slices.SortFunc(functions, func(a, b Function) int {
		return strings.Compare(a.Go.Name(), b.Go.Name())
	})

	return functions
}

func (p Package) Function(name string) (Function, error) {
	f, ok := p.Go.Members[name].(*ssa.Function)
	if !ok {
		return Function{}, Errorf("function '%s' not found", token.NoPos, name)
	}

	return Function{f}, nil
}

func (f Function) Entry() *ssa.BasicBlock {
	return f.Go.Blocks[0]
}

func ParseToSSA(text, path string) Package {
	fileSet := token.NewFileSet()

	parseMode := parser.ParseComments

	file, err := parser.ParseFile(fileSet, path, text, parseMode)
	if err != nil {
		panic(fmt.Errorf("parse file: %w", err))
	}

	files := []*ast.File{file}
	pkg := types.NewPackage(path, file.Name.Name)
	config := &types.Config{
		Context:                  nil,
		GoVersion:                "",
		IgnoreFuncBodies:         false,
		FakeImportC:              false,
		Error:                    nil,
		Importer:                 importer.Default(),
		Sizes:                    nil,
		DisableUnusedImportCheck: false,
	}

	buildMode := ssa.SanityCheckFunctions | ssa.GlobalDebug

	ssaPkg, _, err := ssautil.BuildPackage(config, fileSet, pkg, files, buildMode)
	if err != nil {
		panic(fmt.Errorf("build package: %w", err))
	}

	return Package{
		Go:      ssaPkg,
		FileSet: fileSet,
	}
}
