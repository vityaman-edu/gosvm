package gofancy

import (
	"bytes"
	"fmt"
	"io"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/formatters"
	"github.com/alecthomas/chroma/v2/styles"
)

type ChromaWriter interface {
	ChromaWriteTo(writer io.Writer) (int64, error)
}

//nolint:gochecknoglobals // Build the immutable terminal style once.
var terminalStyle = newTerminalStyle()

func TerminalStyle() *chroma.Style {
	return terminalStyle
}

func newTerminalStyle() *chroma.Style {
	builder := styles.Get("monokai").Builder()
	builder.Add(chroma.Text, "noinherit")
	builder.Add(chroma.Name, "noinherit")
	builder.Add(chroma.Punctuation, "noinherit")
	builder.Add(chroma.NameLabel, "noinherit bold")

	style, err := builder.Build()
	if err != nil {
		panic(err)
	}

	return style
}

// WriteChroma tokenizes a value and renders the result for a true-color terminal.
func WriteChroma[T any](
	writer io.Writer, value T, tokenize func(T) (chroma.Iterator, error),
) (int64, error) {
	tokens, err := tokenize(value)
	if err != nil {
		return 0, err
	}

	// Chroma's terminal formatter discards errors from its output writer.
	var output bytes.Buffer

	err = formatters.TTY16m.Format(&output, TerminalStyle(), tokens)
	if err != nil {
		return 0, fmt.Errorf("format Chroma tokens: %w", err)
	}

	n, err := output.WriteTo(writer)
	if err != nil {
		return n, fmt.Errorf("write highlighted text: %w", err)
	}

	return n, nil
}
