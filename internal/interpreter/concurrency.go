package interpreter

import gossa "golang.org/x/tools/go/ssa"

func (interp *Interpreter) interpretGo(state *State, _ *gossa.Go) []*State {
	return interp.unsupported(state)
}

func (interp *Interpreter) interpretMakeChan(state *State, _ *gossa.MakeChan) []*State {
	return interp.unsupported(state)
}

func (interp *Interpreter) interpretSelect(state *State, _ *gossa.Select) []*State {
	return interp.unsupported(state)
}

func (interp *Interpreter) interpretSend(state *State, _ *gossa.Send) []*State {
	return interp.unsupported(state)
}
