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

func (f TestFile) WriteTo(writer io.Writer) (int64, error) {
	var buf bytes.Buffer

	f.writeFile(&buf)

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

func (f TestFile) writeFile(buf *bytes.Buffer) {
	fmt.Fprintf(buf, "package %s\n\n", f.Package.Go.Pkg.Name())

	if len(f.Suites) == 0 {
		return
	}

	fmt.Fprintln(buf, "import (")

	if f.hasParams() {
		fmt.Fprintln(buf, `"fmt"`)
	}

	if f.needsMath() {
		fmt.Fprintln(buf, `"math"`)
	}

	fmt.Fprintln(buf, `"testing"`)
	fmt.Fprint(buf, ")\n\n")

	for _, suite := range f.Suites {
		suite.writeTest(buf)
		fmt.Fprintln(buf)
	}
}

func (f TestFile) hasParams() bool {
	for _, suite := range f.Suites {
		if len(suite.Function.Go.Params) > 0 {
			return true
		}
	}

	return false
}

func (f TestFile) needsMath() bool {
	for _, suite := range f.Suites {
		for _, testCase := range suite.Cases {
			for _, arg := range testCase.Args {
				if strings.HasPrefix(arg.Value, "math.") {
					return true
				}
			}
		}
	}

	return false
}

func (p TestSuite) writeTest(buf *bytes.Buffer) {
	function := p.Function.Go

	fmt.Fprintf(buf, "func %s(t *testing.T) {\n", testName(function.Name()))

	if len(function.Params) == 0 {
		p.writeCall(buf)
	} else {
		p.writeTable(buf)
		fmt.Fprintln(buf)
		p.writeRun(buf)
	}

	fmt.Fprintln(buf, "}")
}

func (p TestSuite) writeCall(buf *bytes.Buffer) {
	function := p.Function.Go

	if p.hasPanic() {
		fmt.Fprintln(buf, "defer func() {")
		fmt.Fprintln(buf, "if r := recover(); r == nil {")
		fmt.Fprintln(buf, `t.Errorf("expected panic")`)
		fmt.Fprintln(buf, "}")
		fmt.Fprintln(buf, "}()")
		fmt.Fprintln(buf)
	}

	fmt.Fprintf(buf, "%s%s()\n", discard(function.Signature.Results().Len()), function.Name())
}

func (p TestSuite) writeTable(buf *bytes.Buffer) {
	params := p.Function.Go.Params

	fmt.Fprintln(buf, "var tests = []struct {")

	for _, param := range params {
		fmt.Fprintf(buf, "%s %s\n", param.Name(), param.Type().String())
	}

	if p.hasPanic() {
		fmt.Fprintln(buf, "isPanic bool")
	}

	fmt.Fprintln(buf, "}{")

	for _, testCase := range p.Cases {
		fmt.Fprintln(buf, "{")

		for _, param := range params {
			arg, ok := testCase.arg(param.Name())
			if !ok {
				panic(fmt.Sprintf("test case has no value for parameter %q", param.Name()))
			}

			fmt.Fprintf(buf, "%s: %s,\n", param.Name(), literal(param.Type(), arg))
		}

		if testCase.IsPanic {
			fmt.Fprintln(buf, "isPanic: true,")
		}

		fmt.Fprintln(buf, "},")
	}

	fmt.Fprintln(buf, "}")
}

func (p TestSuite) writeRun(buf *bytes.Buffer) {
	function := p.Function.Go

	fmt.Fprintln(buf, "for _, tt := range tests {")
	fmt.Fprintf(buf, "t.Run(%s, func(t *testing.T) {\n", p.runName())

	if p.hasPanic() {
		p.writeRecover(buf)
	}

	fmt.Fprintf(buf, "%s%s(%s)\n", discard(function.Signature.Results().Len()), function.Name(), p.args())
	fmt.Fprintln(buf, "})")
	fmt.Fprintln(buf, "}")
}

func (p TestSuite) writeRecover(buf *bytes.Buffer) {
	fmt.Fprintln(buf, "if tt.isPanic {")
	fmt.Fprintln(buf, "defer func() {")
	fmt.Fprintln(buf, "if r := recover(); r == nil {")
	fmt.Fprintln(buf, `t.Errorf("expected panic")`)
	fmt.Fprintln(buf, "}")
	fmt.Fprintln(buf, "}()")
	fmt.Fprintln(buf, "}")
	fmt.Fprintln(buf)
}

func (p TestSuite) hasPanic() bool {
	for _, testCase := range p.Cases {
		if testCase.IsPanic {
			return true
		}
	}

	return false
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
	case types.Float32, types.Float64:
		return "%g"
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
