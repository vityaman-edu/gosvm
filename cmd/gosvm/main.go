package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/vityaman-edu/gosvm/internal/svm"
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

	return "/dev/stdin"
}

func main() {
	defaultLimit := 128
	defaultSeed := uint64(1)

	function := flag.String("function", "", "function name to analyze")
	limit := flag.Int("limit", defaultLimit, "maximum number of scheduler polls")
	seed := flag.Uint64("seed", defaultSeed, "random seed")
	printSSA := flag.Bool("print-ssa", false, "print SSA to stderr")
	printSMT := flag.Bool("print-smt", false, "print SMT to stderr")
	printPath := flag.Bool("print-path", false, "print terminated paths to stderr")
	printInterruptedPath := flag.Bool("print-interrupted-path", false, "print interrupted paths to stderr")

	flag.Parse()

	path := FlagPath()

	svm.Go(svm.Input{
		Text:                 ParseText(path),
		Path:                 path,
		Function:             *function,
		Limit:                *limit,
		Seed:                 *seed,
		PrintSSA:             *printSSA,
		PrintSMT:             *printSMT,
		PrintPath:            *printPath,
		PrintInterruptedPath: *printInterruptedPath,
	})
}
