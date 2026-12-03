package gossa

import (
	"bytes"
	"fmt"
	"io"

	"github.com/alecthomas/chroma/v2"
	"github.com/vityaman-edu/gosvm/internal/gofancy"
	"golang.org/x/tools/go/ssa"
)

const ssaIdentifier = `[\p{L}_][\p{L}\p{Nd}_$]*`

//nolint:gochecknoglobals,exhaustruct_v5 // The shared lexer caches its rules and uses Chroma's config defaults.
var ssaLexer = chroma.MustNewLexer(&chroma.Config{Name: "Go SSA"}, ssaRules)

type Value struct {
	Go ssa.Value
}

type Instruction struct {
	Go ssa.Instruction
}

var (
	_ gofancy.ChromaWriter = (*Value)(nil)
	_ gofancy.ChromaWriter = (*Instruction)(nil)
	_ gofancy.ChromaWriter = (*Package)(nil)
	_ gofancy.ChromaWriter = (*Function)(nil)
)

// ChromaWriteTo highlights the operand spelling of the value.
func (v Value) ChromaWriteTo(writer io.Writer) (int64, error) {
	return gofancy.WriteChroma(writer, v.Go, LexValue) //nolint:wrapcheck // Errors already have context.
}

// ChromaWriteTo highlights the instruction's disassembly.
func (i Instruction) ChromaWriteTo(writer io.Writer) (int64, error) {
	return gofancy.WriteChroma(writer, i.Go, LexInstruction) //nolint:wrapcheck // Errors already have context.
}

// ChromaWriteTo highlights the package's function disassembly.
func (p Package) ChromaWriteTo(writer io.Writer) (int64, error) {
	return gofancy.WriteChroma[io.WriterTo](writer, p, lexSSADump)
}

// ChromaWriteTo highlights the disassembly from ssa.Function.WriteTo.
func (f Function) ChromaWriteTo(writer io.Writer) (int64, error) {
	return gofancy.WriteChroma[io.WriterTo](writer, f.Go, lexSSADump)
}

func lexSSADump(dump io.WriterTo) (chroma.Iterator, error) {
	var text bytes.Buffer

	_, err := dump.WriteTo(&text)
	if err != nil {
		return nil, fmt.Errorf("write SSA dump: %w", err)
	}

	return lexSSA(text.String())
}

// LexInstruction tokenizes the instruction's disassembly.
func LexInstruction(instr ssa.Instruction) (chroma.Iterator, error) {
	return lexSSA(instr.String())
}

// LexValue tokenizes the operand representation of an SSA value.
func LexValue(value ssa.Value) (chroma.Iterator, error) {
	name := value.Name()

	var kind chroma.TokenType

	switch value.(type) {
	case *ssa.Const:
		return lexSSA(name)
	case *ssa.Builtin:
		kind = chroma.NameBuiltin
	case *ssa.Function:
		kind = chroma.NameFunction
	default:
		kind = chroma.NameVariable
	}

	return chroma.Literator(chroma.Token{Type: kind, Value: name}), nil
}

func lexSSA(text string) (chroma.Iterator, error) {
	options := &chroma.TokeniseOptions{State: "root", Nested: false, EnsureLF: false}

	tokens, err := ssaLexer.Tokenise(options, text)
	if err != nil {
		return nil, fmt.Errorf("lex Go SSA: %w", err)
	}

	return tokens, nil
}

//nolint:exhaustruct_v5 // These Chroma rules use the default state transition.
func ssaRules() chroma.Rules {
	return chroma.Rules{
		"root": {
			{Pattern: `\s+`, Type: chroma.TextWhitespace},
			{Pattern: `"(?:[^"\\]|\\.)*"`, Type: chroma.LiteralStringDouble},
			{Pattern: `(?:;|#(?![0-9]))[^\r\n]*`, Type: chroma.CommentSingle},
			{
				Pattern: `\b(jump|goto|else)([ \t]+)(-?[0-9]+)\b`,
				Type:    chroma.ByGroups(chroma.Keyword, chroma.TextWhitespace, chroma.NameLabel),
			},
			{
				Pattern: `(-?[0-9]+)(:)(?=[ \t])`,
				Type:    chroma.ByGroups(chroma.NameLabel, chroma.Punctuation),
			},
			{
				Pattern: chroma.Words(`(?<=^[ \t]*(?:t[0-9]+ = )?)`, `(?=[\s,]|$)`,
					"change interface", "changetype", "const", "convert", "defer", "extract", "func", "go", "if",
					"invoke", "local", "make closure", "make", "multiconvert", "new", "next",
					"package", "panic", "phi", "range", "return", "rundefers", "select", "send", "slice to array pointer",
					"slice", "type", "typeassert", "var",
				),
				Type: chroma.Keyword,
			},
			{
				Pattern: chroma.Words("", `\b`,
					"any", "bool", "byte", "chan", "complex64", "complex128", "error", "float32",
					"float64", "func", "int", "int8", "int16", "int32", "int64", "interface", "map",
					"rune", "string", "struct", "uint", "uint8", "uint16", "uint32", "uint64", "uintptr",
				),
				Type: chroma.KeywordType,
			},
			{Pattern: `(?:false|nil|true)\b`, Type: chroma.KeywordConstant},
			{Pattern: `#[0-9]+`, Type: chroma.LiteralNumberInteger},
			{Pattern: `[0-9]+(?:\.[0-9]+)?(?:[eE][+-]?[0-9]+)?i?`, Type: chroma.LiteralNumber},
			{Pattern: ssaIdentifier + `(?=\()`, Type: chroma.NameFunction},
			{Pattern: ssaIdentifier, Type: chroma.NameVariable},
			{Pattern: `<-|<<|>>|&\^|<=|>=|==|!=|&&|\|\||[+*/%&|^!~<>=-]`, Type: chroma.Operator},
			{Pattern: `[()\[\]{}.,:]`, Type: chroma.Punctuation},
			{Pattern: `.`, Type: chroma.Text},
		},
	}
}
