package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/vityaman-edu/gosvm/internal/smt"
	"github.com/vityaman-edu/gosvm/internal/svm"
)

const (
	autoUTPath    = "auto"
	defaultUTPath = "/dev/null"
	stdinPath     = "/dev/stdin"
	stderrPath    = "/dev/stderr"
)

func ParseText(path string) string {
	text, err := os.ReadFile(path) //nolint:gosec // The path is a user-provided argument.
	if err != nil {
		panic(err)
	}

	return string(text)
}

func FlagPath() string {
	if flag.NArg() > 1 {
		fmt.Fprintf(os.Stderr, "expected at most one positional argument, got %d\n", flag.NArg())
		flag.Usage()
		os.Exit(2) //nolint:mnd // Exit code for a usage error.
	}

	if flag.NArg() == 1 {
		return flag.Arg(0)
	}

	return stdinPath
}

func ResolveUTPath(utPath, path string) string {
	if utPath != autoUTPath {
		return utPath
	}

	if path == stdinPath {
		return stderrPath
	}

	name := strings.TrimSuffix(filepath.Base(path), ".go") + "_gosvm_test.go"

	return filepath.Join(filepath.Dir(path), name)
}

func main() {
	defaultLimit := 128
	defaultSeed := uint64(1)

	functionRe := flag.String("function-re", "", "regular expression to select the functions; empty matches all")
	limit := flag.Int("limit", defaultLimit, "maximum number of scheduler polls")
	seed := flag.Uint64("seed", defaultSeed, "random seed")
	lightCheckRlimit := flag.Uint("light-check-rlimit", smt.LightCheckRlimitDefault, "Z3 rlimit for light checks")
	heavyCheckRlimit := flag.Uint("heavy-check-rlimit", smt.HeavyCheckRlimitDefault, "Z3 rlimit for heavy checks")
	utPath := flag.String("ut-path", defaultUTPath, "path to write the generated test file; 'auto' picks it near input")
	printSSA := flag.Bool("print-ssa", false, "print SSA to stderr")
	printSMT := flag.Bool("print-smt", false, "print SMT to stderr")
	printPath := flag.Bool("print-path", false, "print terminated paths to stderr")
	printInterruptedPath := flag.Bool("print-interrupted-path", false, "print interrupted paths to stderr")

	flag.Parse()

	path := FlagPath()

	svm.Go(&svm.Input{
		Text:             ParseText(path),
		Path:             path,
		FunctionRe:       regexp.MustCompile(*functionRe),
		Limit:            *limit,
		Seed:             *seed,
		LightCheckRlimit: *lightCheckRlimit,
		HeavyCheckRlimit: *heavyCheckRlimit,
		PrintSSA:         *printSSA,
		LogConf: svm.LogConfig{
			PrintSMT:             *printSMT,
			PrintPath:            *printPath,
			PrintInterruptedPath: *printInterruptedPath,
		},
		UTPath: ResolveUTPath(*utPath, path),
	})
}
