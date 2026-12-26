package interpreter

import (
	"github.com/vityaman-edu/gosvm/internal/ssa"
	gossa "golang.org/x/tools/go/ssa"
)

func (interp *Interpreter) interpretChangeInterface(
	_ *State,
	instr *gossa.ChangeInterface,
) ([]*State, error) {
	return nil, ssa.Errorf("ChangeInterface is not supported", instr.Pos())
}

func (interp *Interpreter) interpretChangeType(_ *State, instr *gossa.ChangeType) ([]*State, error) {
	return nil, ssa.Errorf("ChangeType is not supported", instr.Pos())
}

func (interp *Interpreter) interpretConvert(_ *State, instr *gossa.Convert) ([]*State, error) {
	return nil, ssa.Errorf("Convert is not supported", instr.Pos())
}

func (interp *Interpreter) interpretMultiConvert(_ *State, instr *gossa.MultiConvert) ([]*State, error) {
	return nil, ssa.Errorf("MultiConvert is not supported", instr.Pos())
}

func (interp *Interpreter) interpretTypeAssert(_ *State, instr *gossa.TypeAssert) ([]*State, error) {
	return nil, ssa.Errorf("TypeAssert is not supported", instr.Pos())
}
