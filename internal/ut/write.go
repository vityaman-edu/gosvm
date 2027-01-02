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

	f.writePanicHelpers(buf)
}

func (f TestFile) needsMath() bool {
	for _, suite := range f.Suites {
		for _, testCase := range suite.Cases {
			lines := testCase.Setup
			for _, arg := range testCase.Args {
				lines = append(lines, arg.Value)
			}

			for _, line := range lines {
				if strings.Contains(line, "math.") {
					return true
				}
			}
		}
	}

	return false
}

func (f TestFile) hasPanicSafety(safety TestPanicSafety) bool {
	for _, suite := range f.Suites {
		for _, testCase := range suite.Cases {
			if testCase.PanicSafety == safety {
				return true
			}
		}
	}

	return false
}

func (f TestFile) writePanicHelpers(buf *bytes.Buffer) {
	if f.hasPanicSafety(TestPanicUnsafe) {
		f.writeExpectPanic(buf)
		fmt.Fprintln(buf)
	}

	if f.hasPanicSafety(TestPanicUnknown) {
		f.writeRecoverPanic(buf)
	}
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

func (f TestFile) writeRecoverPanic(buf *bytes.Buffer) {
	fmt.Fprintln(buf, "func recoverPanic(f func()) {")
	fmt.Fprintln(buf, "defer func() {")
	fmt.Fprintln(buf, "recover()")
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

	for _, line := range testCase.Setup {
		fmt.Fprintln(buf, line)
	}

	for _, param := range function.Params {
		arg, ok := testCase.arg(param.Name())
		if !ok {
			panic(fmt.Sprintf("test case has no value for parameter %q", param.Name()))
		}

		fmt.Fprintf(buf, "var %s %s = %s\n", param.Name(), goType(param.Type()), arg.Value)
	}

	switch testCase.PanicSafety {
	case TestPanicUnsafe:
		fmt.Fprintln(buf, "expectPanic(t, func() {")
		p.writeCall(buf)
		fmt.Fprintln(buf, "})")
	case TestPanicUnknown:
		fmt.Fprintln(buf, "recoverPanic(func() {")
		p.writeCall(buf)
		fmt.Fprintln(buf, "})")
	default:
		p.writeCall(buf)
	}

	fmt.Fprintln(buf, "})")
}

func (p TestSuite) writeCall(buf *bytes.Buffer) {
	function := p.Function.Go

	fmt.Fprintf(buf, "%s%s(%s)\n", discard(function.Signature.Results().Len()), function.Name(), p.args())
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

	switch testCase.PanicSafety {
	case TestPanicSafe:
	case TestPanicUnsafe:
		name += "_panic"
	case TestPanicUnknown:
		name += "_unknown"
	}

	return name
}

func (c TestCase) param() string {
	if c.PanicSafety == TestPanicUnsafe {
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
