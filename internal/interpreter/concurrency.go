package interpreter

import (
	"github.com/vityaman-edu/gosvm/internal/ssa"
	gossa "golang.org/x/tools/go/ssa"
)

func (interp *Interpreter) interpretGo(_ *State, instr *gossa.Go) ([]*State, error) {
	return nil, ssa.Errorf("Go is not supported", instr.Pos())
}

func (interp *Interpreter) interpretMakeChan(_ *State, instr *gossa.MakeChan) ([]*State, error) {
	return nil, ssa.Errorf("MakeChan is not supported", instr.Pos())
}

func (interp *Interpreter) interpretSelect(_ *State, instr *gossa.Select) ([]*State, error) {
	return nil, ssa.Errorf("Select is not supported", instr.Pos())
}

func (interp *Interpreter) interpretSend(_ *State, instr *gossa.Send) ([]*State, error) {
	return nil, ssa.Errorf("Send is not supported", instr.Pos())
}
