package interpreter

import (
	"github.com/vityaman-edu/gosvm/internal/ssa"
	gossa "golang.org/x/tools/go/ssa"
)

func (interp *Interpreter) interpretAlloc(_ *State, instr *gossa.Alloc) ([]*State, error) {
	return nil, ssa.Errorf("Alloc is not supported", instr.Pos())
}

func (interp *Interpreter) interpretExtract(_ *State, instr *gossa.Extract) ([]*State, error) {
	return nil, ssa.Errorf("Extract is not supported", instr.Pos())
}

func (interp *Interpreter) interpretField(_ *State, instr *gossa.Field) ([]*State, error) {
	return nil, ssa.Errorf("Field is not supported", instr.Pos())
}

func (interp *Interpreter) interpretFieldAddr(_ *State, instr *gossa.FieldAddr) ([]*State, error) {
	return nil, ssa.Errorf("FieldAddr is not supported", instr.Pos())
}

func (interp *Interpreter) interpretIndex(_ *State, instr *gossa.Index) ([]*State, error) {
	return nil, ssa.Errorf("Index is not supported", instr.Pos())
}

func (interp *Interpreter) interpretIndexAddr(_ *State, instr *gossa.IndexAddr) ([]*State, error) {
	return nil, ssa.Errorf("IndexAddr is not supported", instr.Pos())
}

func (interp *Interpreter) interpretLookup(_ *State, instr *gossa.Lookup) ([]*State, error) {
	return nil, ssa.Errorf("Lookup is not supported", instr.Pos())
}

func (interp *Interpreter) interpretMakeInterface(state *State, instr *gossa.MakeInterface) ([]*State, error) {
	return nil, interp.interpretValue(state, instr)
}

func (interp *Interpreter) interpretMakeMap(_ *State, instr *gossa.MakeMap) ([]*State, error) {
	return nil, ssa.Errorf("MakeMap is not supported", instr.Pos())
}

func (interp *Interpreter) interpretMakeSlice(_ *State, instr *gossa.MakeSlice) ([]*State, error) {
	return nil, ssa.Errorf("MakeSlice is not supported", instr.Pos())
}

func (interp *Interpreter) interpretMapUpdate(_ *State, instr *gossa.MapUpdate) ([]*State, error) {
	return nil, ssa.Errorf("MapUpdate is not supported", instr.Pos())
}

func (interp *Interpreter) interpretSlice(_ *State, instr *gossa.Slice) ([]*State, error) {
	return nil, ssa.Errorf("Slice is not supported", instr.Pos())
}

func (interp *Interpreter) interpretSliceToArrayPointer(
	_ *State,
	instr *gossa.SliceToArrayPointer,
) ([]*State, error) {
	return nil, ssa.Errorf("SliceToArrayPointer is not supported", instr.Pos())
}

func (interp *Interpreter) interpretStore(_ *State, instr *gossa.Store) ([]*State, error) {
	return nil, ssa.Errorf("Store is not supported", instr.Pos())
}
