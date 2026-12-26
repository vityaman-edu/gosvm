package main

import (
	"flag"
	"io"
	"os"

	"github.com/vityaman-edu/gosvm/internal/svm"
)

func ParseText() string {
	text, err := io.ReadAll(os.Stdin)
	if err != nil {
		panic(err)
	}

	return string(text)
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

	flag.Parse()

	svm.Go(svm.Input{
		Text:      ParseText(),
		Function:  *function,
		Limit:     *limit,
		Seed:      *seed,
		PrintSSA:  *printSSA,
		PrintSMT:  *printSMT,
		PrintPath: *printPath,
	})
}
