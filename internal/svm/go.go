package svm

import (
	"errors"
	"fmt"
	"os"

	"github.com/vityaman-edu/gosvm/internal/ssa"
)

type Input struct {
	Text     string
	Path     string
	Function string
	UTPath   string
	Limit    int
	Seed     uint64
	PrintSSA bool
	LogConf  LogConfig
}

func Go(input *Input) {
	pkg := ssa.ParseToSSA(input.Text, input.Path)

	if input.PrintSSA {
		_, err := pkg.ChromaWriteTo(os.Stderr)
		if err != nil {
			panic(err)
		}
	}

	err := goSSA(pkg, input)
	if err != nil {
		if compact, ok := errors.AsType[*ssa.CompactError](err); ok {
			err = compact.Expand(pkg.FileSet)
		}

		panic(err)
	}
}

func goSSA(pkg ssa.Package, input *Input) error {
	function, err := pkg.Function(input.Function)
	if err != nil {
		return fmt.Errorf("look up function %q: %w", input.Function, err)
	}

	err = loop(loopInput{
		Function: function,
		FileSet:  pkg.FileSet,
		Limit:    input.Limit,
		Seed:     input.Seed,
		LogConf:  input.LogConf,
		UTPath:   input.UTPath,
	})
	if err != nil {
		return fmt.Errorf("run loop: %w", err)
	}

	return nil
}
