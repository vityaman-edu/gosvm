package interpreter

import gossa "golang.org/x/tools/go/ssa"

func (interp *Interpreter) interpretNext(state *State, _ *gossa.Next) []*State {
	return interp.unsupported(state)
}

func (interp *Interpreter) interpretRange(state *State, _ *gossa.Range) []*State {
	return interp.unsupported(state)
}
