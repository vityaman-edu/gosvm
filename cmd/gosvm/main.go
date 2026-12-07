package main

import (
	"flag"
	"io"
	"os"

	"github.com/vityaman-edu/gosvm/internal/gosvm"
)

func ParseText() string {
	text, err := io.ReadAll(os.Stdin)
	if err != nil {
		panic(err)
	}

	return string(text)
}

func main() {
	const defaultLimit = 128

	function := flag.String("function", "", "function name to analyze")
	limit := flag.Int("limit", defaultLimit, "maximum number of scheduler polls")
	printSSA := flag.Bool("print-ssa", false, "print SSA to stderr")
	printSMT := flag.Bool("print-smt", false, "print SMT to stderr")

	flag.Parse()

	gosvm.Go(gosvm.Input{
		Text:     ParseText(),
		Function: *function,
		Limit:    *limit,
		PrintSSA: *printSSA,
		PrintSMT: *printSMT,
	})
}
