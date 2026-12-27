package ut

import (
	"bytes"
	"fmt"
	"go/format"
	"go/types"
	"io"
	"strings"
	"unicode"
	"unicode/utf8"
)

func (p TestSuite) WriteTo(writer io.Writer) (int64, error) {
	var buf bytes.Buffer

	p.writeFile(&buf)

	source, err := format.Source(buf.Bytes())
	if err != nil {
		return 0, fmt.Errorf("format test file: %w", err)
	}

	written, err := writer.Write(source)
	if err != nil {
		return int64(written), fmt.Errorf("write test file: %w", err)
	}

	return int64(written), nil
}

func (p TestSuite) writeFile(buf *bytes.Buffer) {
	function := p.Function.Go

	fmt.Fprintf(buf, "package %s\n\n", function.Pkg.Pkg.Name())

	fmt.Fprintln(buf, "import (")

	if len(function.Params) > 0 {
		fmt.Fprintln(buf, `"fmt"`)
	}

	fmt.Fprintln(buf, `"testing"`)
	fmt.Fprint(buf, ")\n\n")

	fmt.Fprintf(buf, "func %s(t *testing.T) {\n", testName(function.Name()))
	p.writeTable(buf)
	fmt.Fprintln(buf)
	p.writeRun(buf)
	fmt.Fprintln(buf, "}")
}

func (p TestSuite) writeTable(buf *bytes.Buffer) {
	params := p.Function.Go.Params

	fmt.Fprintln(buf, "var tests = []struct {")

	for _, param := range params {
		fmt.Fprintf(buf, "%s %s\n", param.Name(), param.Type().String())
	}

	fmt.Fprintln(buf, "}{")

	for _, c := range p.Cases {
		fmt.Fprintln(buf, "{")

		for _, param := range params {
			arg, ok := c.arg(param.Name())
			if !ok {
				panic(fmt.Sprintf("test case has no value for parameter %q", param.Name()))
			}

			fmt.Fprintf(buf, "%s: %s,\n", param.Name(), literal(param.Type(), arg))
		}

		fmt.Fprintln(buf, "},")
	}

	fmt.Fprintln(buf, "}")
}

func (p TestSuite) writeRun(buf *bytes.Buffer) {
	function := p.Function.Go

	fmt.Fprintln(buf, "for _, tt := range tests {")
	fmt.Fprintf(buf, "t.Run(%s, func(t *testing.T) {\n", p.runName())
	fmt.Fprintf(buf, "%s%s(%s)\n", discard(function.Signature.Results().Len()), function.Name(), p.args())
	fmt.Fprintln(buf, "})")
	fmt.Fprintln(buf, "}")
}

func (p TestSuite) runName() string {
	params := p.Function.Go.Params
	parts := make([]string, 0, len(params))

	for _, param := range params {
		parts = append(parts, param.Name()+"="+verb(param.Type()))
	}

	if len(parts) == 0 {
		return `"case"`
	}

	return fmt.Sprintf("fmt.Sprintf(%q, %s)", strings.Join(parts, ", "), p.args())
}

func (p TestSuite) args() string {
	params := p.Function.Go.Params
	args := make([]string, 0, len(params))

	for _, param := range params {
		args = append(args, "tt."+param.Name())
	}

	return strings.Join(args, ", ")
}

func (c TestCase) arg(name string) (Argument, bool) {
	for _, arg := range c.Args {
		if arg.Name == name {
			return arg, true
		}
	}

	return Argument{Name: "", Value: ""}, false
}

func literal(typ types.Type, arg Argument) string {
	verb(typ)

	return arg.Value
}

func verb(typ types.Type) string {
	basic, ok := typ.(*types.Basic)
	if !ok {
		panic(fmt.Sprintf("unsupported type %s", typ))
	}

	switch basic.Kind() {
	case types.Int:
		return "%d"
	case types.Bool:
		return "%t"
	default:
		panic(fmt.Sprintf("unsupported type %s", typ))
	}
}

func discard(results int) string {
	if results == 0 {
		return ""
	}

	return strings.Repeat("_, ", results-1) + "_ = "
}

func testName(function string) string {
	if function == "" {
		panic("function name is empty")
	}

	r, size := utf8.DecodeRuneInString(function)

	return "Test" + string(unicode.ToUpper(r)) + function[size:] + "ViaGoSVM"
}
