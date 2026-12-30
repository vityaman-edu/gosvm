package ut

import (
	"bytes"
	"fmt"
	"go/format"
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

	if f.needsMath() {
		fmt.Fprintln(buf, `"math"`)
	}

	fmt.Fprintln(buf, `"testing"`)
	fmt.Fprint(buf, ")\n\n")

	for _, suite := range f.Suites {
		suite.writeTest(buf)
		fmt.Fprintln(buf)
	}

	if f.hasPanic() {
		f.writeExpectPanic(buf)
	}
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

func (f TestFile) hasPanic() bool {
	for _, suite := range f.Suites {
		for _, testCase := range suite.Cases {
			if testCase.IsPanic {
				return true
			}
		}
	}

	return false
}

func (f TestFile) writeExpectPanic(buf *bytes.Buffer) {
	fmt.Fprintln(buf, "func expectPanic(t *testing.T, f func()) {")
	fmt.Fprintln(buf, "defer func() {")
	fmt.Fprintln(buf, "if r := recover(); r == nil {")
	fmt.Fprintln(buf, `t.Errorf("expected panic")`)
	fmt.Fprintln(buf, "}")
	fmt.Fprintln(buf, "}()")
	fmt.Fprintln(buf)
	fmt.Fprintln(buf, "f()")
	fmt.Fprintln(buf, "}")
}

func (p TestSuite) writeTest(buf *bytes.Buffer) {
	function := p.Function.Go

	fmt.Fprintf(buf, "func %s(t *testing.T) {\n", testName(function.Name()))

	for i, testCase := range p.Cases {
		if i > 0 {
			fmt.Fprintln(buf)
		}

		p.writeCase(buf, testCase)
	}

	fmt.Fprintln(buf, "}")
}

func (p TestSuite) writeCase(buf *bytes.Buffer, testCase TestCase) {
	function := p.Function.Go

	fmt.Fprintf(buf, "t.Run(%q, func(%s *testing.T) {\n", p.caseName(testCase), testCase.param())

	for _, param := range function.Params {
		arg, ok := testCase.arg(param.Name())
		if !ok {
			panic(fmt.Sprintf("test case has no value for parameter %q", param.Name()))
		}

		fmt.Fprintf(buf, "var %s %s = %s\n", param.Name(), param.Type().String(), arg.Value)
	}

	if testCase.IsPanic {
		fmt.Fprintln(buf, "expectPanic(t, func() {")
		fmt.Fprintf(buf, "%s%s(%s)\n", discard(function.Signature.Results().Len()), function.Name(), p.args())
		fmt.Fprintln(buf, "})")
	} else {
		fmt.Fprintf(buf, "%s%s(%s)\n", discard(function.Signature.Results().Len()), function.Name(), p.args())
	}

	fmt.Fprintln(buf, "})")
}

func (p TestSuite) caseName(testCase TestCase) string {
	parts := make([]string, 0, len(p.Function.Go.Params))

	for _, param := range p.Function.Go.Params {
		arg, _ := testCase.arg(param.Name())
		parts = append(parts, param.Name()+"="+arg.Value)
	}

	name := strings.Join(parts, ",")
	if name == "" {
		name = "case"
	}

	if testCase.IsPanic {
		name += "_panic"
	}

	return name
}

func (c TestCase) param() string {
	if c.IsPanic {
		return "t"
	}

	return "_"
}

func (p TestSuite) args() string {
	params := p.Function.Go.Params
	args := make([]string, 0, len(params))

	for _, param := range params {
		args = append(args, param.Name())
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
