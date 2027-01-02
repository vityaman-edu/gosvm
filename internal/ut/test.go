package ut

import (
	"github.com/vityaman-edu/gosvm/internal/ssa"
)

type TestPanicSafety int

const (
	TestPanicSafe TestPanicSafety = iota
	TestPanicUnsafe
	TestPanicUnknown
)

type TestFile struct {
	Package ssa.Package
	Suites  []TestSuite
}

type TestSuite struct {
	Function ssa.Function
	Cases    []TestCase
}

type TestCase struct {
	Args        []Argument
	Setup       []string
	PanicSafety TestPanicSafety
}

type Argument struct {
	Name  string
	Value string
}
