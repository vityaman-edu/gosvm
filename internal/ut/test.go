package ut

import (
	"github.com/vityaman-edu/gosvm/internal/ssa"
)

type TestSuite struct {
	Function ssa.Function
	Cases    []TestCase
}

type TestCase struct {
	Args []Argument
}

type Argument struct {
	Name  string
	Value string
}
