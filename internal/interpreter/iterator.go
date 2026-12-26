package interpreter

import (
	"github.com/vityaman-edu/gosvm/internal/ssa"
	gossa "golang.org/x/tools/go/ssa"
)

func (interp *Interpreter) interpretNext(_ *State, instr *gossa.Next) ([]*State, error) {
	return nil, ssa.Errorf("Next is not supported", instr.Pos())
}

func (interp *Interpreter) interpretRange(_ *State, instr *gossa.Range) ([]*State, error) {
	return nil, ssa.Errorf("Range is not supported", instr.Pos())
}
