package interpreter

import gossa "golang.org/x/tools/go/ssa"

func (interp *Interpreter) interpretAlloc(state *State, _ *gossa.Alloc) []*State {
	return interp.unsupported(state)
}

func (interp *Interpreter) interpretExtract(state *State, _ *gossa.Extract) []*State {
	return interp.unsupported(state)
}

func (interp *Interpreter) interpretField(state *State, _ *gossa.Field) []*State {
	return interp.unsupported(state)
}

func (interp *Interpreter) interpretFieldAddr(state *State, _ *gossa.FieldAddr) []*State {
	return interp.unsupported(state)
}

func (interp *Interpreter) interpretIndex(state *State, _ *gossa.Index) []*State {
	return interp.unsupported(state)
}

func (interp *Interpreter) interpretIndexAddr(state *State, _ *gossa.IndexAddr) []*State {
	return interp.unsupported(state)
}

func (interp *Interpreter) interpretLookup(state *State, _ *gossa.Lookup) []*State {
	return interp.unsupported(state)
}

func (interp *Interpreter) interpretMakeInterface(state *State, instr *gossa.MakeInterface) []*State {
	return interp.interpretValue(state, instr)
}

func (interp *Interpreter) interpretMakeMap(state *State, _ *gossa.MakeMap) []*State {
	return interp.unsupported(state)
}

func (interp *Interpreter) interpretMakeSlice(state *State, _ *gossa.MakeSlice) []*State {
	return interp.unsupported(state)
}

func (interp *Interpreter) interpretMapUpdate(state *State, _ *gossa.MapUpdate) []*State {
	return interp.unsupported(state)
}

func (interp *Interpreter) interpretSlice(state *State, _ *gossa.Slice) []*State {
	return interp.unsupported(state)
}

func (interp *Interpreter) interpretSliceToArrayPointer(
	state *State,
	_ *gossa.SliceToArrayPointer,
) []*State {
	return interp.unsupported(state)
}

func (interp *Interpreter) interpretStore(state *State, _ *gossa.Store) []*State {
	return interp.unsupported(state)
}
