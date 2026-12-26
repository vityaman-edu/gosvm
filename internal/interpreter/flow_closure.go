package interpreter

import (
	"github.com/vityaman-edu/gosvm/internal/ssa"
	gossa "golang.org/x/tools/go/ssa"
)

func (interp *Interpreter) interpretMakeClosure(_ *State, instr *gossa.MakeClosure) ([]*State, error) {
	return nil, ssa.Errorf("MakeClosure is not supported", instr.Pos())
}

func (interp *Interpreter) interpretDefer(_ *State, instr *gossa.Defer) ([]*State, error) {
	return nil, ssa.Errorf("Defer is not supported", instr.Pos())
}

func (interp *Interpreter) interpretRunDefers(_ *State, instr *gossa.RunDefers) ([]*State, error) {
	return nil, ssa.Errorf("RunDefers is not supported", instr.Pos())
}
