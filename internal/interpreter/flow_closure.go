package interpreter

import gossa "golang.org/x/tools/go/ssa"

func (interp *Interpreter) interpretMakeClosure(state *State, _ *gossa.MakeClosure) []*State {
	return interp.unsupported(state)
}

func (interp *Interpreter) interpretDefer(state *State, _ *gossa.Defer) []*State {
	return interp.unsupported(state)
}

func (interp *Interpreter) interpretRunDefers(state *State, _ *gossa.RunDefers) []*State {
	return interp.unsupported(state)
}
