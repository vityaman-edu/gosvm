package interpreter

import gossa "golang.org/x/tools/go/ssa"

func (interp *Interpreter) interpretChangeInterface(
	state *State,
	_ *gossa.ChangeInterface,
) []*State {
	return interp.unsupported(state)
}

func (interp *Interpreter) interpretChangeType(state *State, _ *gossa.ChangeType) []*State {
	return interp.unsupported(state)
}

func (interp *Interpreter) interpretConvert(state *State, _ *gossa.Convert) []*State {
	return interp.unsupported(state)
}

func (interp *Interpreter) interpretMultiConvert(state *State, _ *gossa.MultiConvert) []*State {
	return interp.unsupported(state)
}

func (interp *Interpreter) interpretTypeAssert(state *State, _ *gossa.TypeAssert) []*State {
	return interp.unsupported(state)
}
