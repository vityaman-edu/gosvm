package ut

import (
	"github.com/vityaman-edu/gosvm/internal/ssa"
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
	Args    []Argument
	IsPanic bool
}

type Argument struct {
	Name  string
	Value string
}
