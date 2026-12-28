package smt

import (
	"fmt"
	"io"

	"github.com/alecthomas/chroma/v2"
	"github.com/ebukreev/go-z3/z3"
	"github.com/vityaman-edu/gosvm/internal/fancy"
)

const (
	smtSymbolChars = `a-zA-Z~!@$%^&*_=+<>.?/-`
	smtSymbol      = `[` + smtSymbolChars + `][0-9` + smtSymbolChars + `]*`
	smtLexemeEnd   = `(?=[\s();]|$)`
)

//nolint:gochecknoglobals,exhaustruct_v5 // The shared lexer caches its rules and uses Chroma's config defaults.
var smtLexer = chroma.MustNewLexer(&chroma.Config{Name: "SMT-LIB"}, smtRules)

type Value struct {
	Z3 z3.Value
}

var _ fancy.ChromaWriter = (*Value)(nil)

// ChromaWriteTo highlights the SMT-LIB expression printed by Z3.
func (v Value) ChromaWriteTo(writer io.Writer) (int64, error) {
	return fancy.WriteChroma(writer, v.Z3, LexValue) //nolint:wrapcheck // Errors already have context.
}

// LexValue tokenizes the S-expression printed by Z3.
func LexValue(value z3.Value) (chroma.Iterator, error) {
	options := &chroma.TokeniseOptions{State: "root", Nested: false, EnsureLF: false}

	tokens, err := smtLexer.Tokenise(options, value.String())
	if err != nil {
		return nil, fmt.Errorf("lex Z3 value: %w", err)
	}

	return tokens, nil
}

//nolint:exhaustruct_v5 // These Chroma rules use the default state transition.
func smtRules() chroma.Rules {
	return chroma.Rules{
		"root": {
			{Pattern: `\s+`, Type: chroma.TextWhitespace},
			{Pattern: `;[^\r\n]*`, Type: chroma.CommentSingle},
			{Pattern: `"(?:[^"]|"")*"`, Type: chroma.LiteralStringDouble},
			{Pattern: `\|[^|\\]*\|`, Type: chroma.NameVariable},
			{Pattern: `:` + smtSymbol, Type: chroma.NameAttribute},
			{Pattern: `#x[0-9a-fA-F]+` + smtLexemeEnd, Type: chroma.LiteralNumberHex},
			{Pattern: `#b[01]+` + smtLexemeEnd, Type: chroma.LiteralNumberBin},
			{Pattern: `[0-9]+\.[0-9]+` + smtLexemeEnd, Type: chroma.LiteralNumberFloat},
			{Pattern: `[0-9]+` + smtLexemeEnd, Type: chroma.LiteralNumberInteger},
			{
				Pattern: chroma.Words("", smtLexemeEnd,
					"!", "_", "as", "assert", "check-sat", "declare-const", "declare-fun", "declare-sort",
					"define-fun", "exists", "forall", "get-model", "let", "match", "set-logic", "set-option",
				),
				Type: chroma.Keyword,
			},
			{
				Pattern: chroma.Words("", smtLexemeEnd, "Array", "BitVec", "Bool", "Real", "String"),
				Type:    chroma.KeywordType,
			},
			{Pattern: chroma.Words("", smtLexemeEnd, "false", "true"), Type: chroma.KeywordConstant},
			{
				Pattern: chroma.Words("", smtLexemeEnd,
					"=", "distinct", "ite", "and", "or", "not", "xor", "=>", "<", "<=", ">", ">=",
					"+", "-", "*", "/", "div", "mod", "rem", "concat", "extract", "select", "store",
					"bvadd", "bvsub", "bvmul", "bvsdiv", "bvudiv", "bvsrem", "bvurem",
					"bvand", "bvor", "bvxor", "bvnot", "bvneg",
					"bvshl", "bvlshr", "bvashr", "sign_extend", "zero_extend",
					"bvslt", "bvsle", "bvsgt", "bvsge", "bvult", "bvule", "bvugt", "bvuge",
				),
				Type: chroma.Operator,
			},
			{Pattern: smtSymbol, Type: chroma.NameVariable},
			{Pattern: `[()]`, Type: chroma.Punctuation},
			{Pattern: `.`, Type: chroma.Text},
		},
	}
}
