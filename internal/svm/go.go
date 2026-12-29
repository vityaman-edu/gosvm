package svm

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"regexp"

	"github.com/vityaman-edu/gosvm/internal/ssa"
	"github.com/vityaman-edu/gosvm/internal/ut"
)

type Input struct {
	Text             string
	Path             string
	FunctionRe       *regexp.Regexp
	UTPath           string
	Limit            int
	Seed             uint64
	LightCheckRlimit uint
	HeavyCheckRlimit uint
	PrintSSA         bool
	LogConf          LogConfig
}

func Go(input *Input) {
	pkg := ssa.ParseToSSA(input.Text, input.Path)

	if input.PrintSSA {
		_, err := pkg.ChromaWriteTo(os.Stderr)
		if err != nil {
			panic(err)
		}
	}

	var suites []ut.TestSuite

	for _, function := range pkg.Functions() {
		if !input.FunctionRe.MatchString(function.Go.Name()) {
			continue
		}

		suite, err := goSSA(pkg, input, function.Go.Name())
		if err != nil {
			panic(expandError(err, pkg))
		}

		suites = append(suites, suite)
	}

	file := ut.TestFile{Package: pkg, Suites: suites}

	err := writeUT(file, input.UTPath)
	if err != nil {
		panic(err)
	}
}

func goSSA(pkg ssa.Package, input *Input, name string) (ut.TestSuite, error) {
	function, err := pkg.Function(name)
	if err != nil {
		return ut.TestSuite{}, fmt.Errorf("look up function %q: %w", name, err)
	}

	suite := loop(loopInput{
		Function:         function,
		FileSet:          pkg.FileSet,
		Limit:            input.Limit,
		Seed:             input.Seed,
		LightCheckRlimit: input.LightCheckRlimit,
		HeavyCheckRlimit: input.HeavyCheckRlimit,
		LogConf:          input.LogConf,
	})

	return suite, nil
}

func writeUT(file ut.TestFile, path string) error {
	var buf bytes.Buffer

	_, err := file.WriteTo(&buf)
	if err != nil {
		return fmt.Errorf("render unit test file %q: %w", path, err)
	}

	output, err := os.Create(path) //nolint:gosec // The path is a user-provided argument.
	if err != nil {
		return fmt.Errorf("create unit test file %q: %w", path, err)
	}
	defer output.Close() //nolint:errcheck // The write result is checked explicitly.

	_, err = output.Write(buf.Bytes())
	if err != nil {
		return fmt.Errorf("write unit test file %q: %w", path, err)
	}

	return nil
}

func expandError(err error, pkg ssa.Package) error {
	if compact, ok := errors.AsType[*ssa.CompactError](err); ok {
		return compact.Expand(pkg.FileSet)
	}

	return err
}
