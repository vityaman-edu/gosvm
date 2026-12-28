package interpreter

import (
	"github.com/ebukreev/go-z3/z3"
	"github.com/vityaman-edu/gosvm/internal/event"
	"github.com/vityaman-edu/gosvm/internal/gosmt"
	gossa "golang.org/x/tools/go/ssa"
)

func (interp *Interpreter) interpretPhi(state *State, instr *gossa.Phi) []*State {
	edgeIndex := state.IP.EdgeIndex()

	if edgeIndex == -1 {
		return interp.unsupported(state)
	}

	target := instr
	source := instr.Edges[edgeIndex]

	value, err := interp.translateValue(state, source)
	if err != nil {
		return interp.unsupported(state)
	}

	interp.store(state, target, value)

	return interp.next(state)
}

func (interp *Interpreter) interpretDebugRef(state *State, _ *gossa.DebugRef) []*State {
	return interp.next(state)
}

func (interp *Interpreter) interpretBinOp(state *State, instr *gossa.BinOp) []*State {
	return interp.interpretValue(state, instr)
}

func (interp *Interpreter) interpretUnOp(state *State, instr *gossa.UnOp) []*State {
	return interp.interpretValue(state, instr)
}

func (interp *Interpreter) interpretValue(state *State, instr gossa.Value) []*State {
	value, err := interp.translateValue(state, instr)
	if err != nil {
		return interp.unsupported(state)
	}

	interp.store(state, instr, value)

	return interp.next(state)
}

func (interp *Interpreter) store(state *State, ssaV gossa.Value, z3V z3.Value) {
	smtV := interp.z3.Simplify(z3V)
	state.Locals.Set(ssaV, smtV)
	interp.observer.OnLocalStore(event.LocalStoreEvent{
		Block:    state.Block(),
		SsaValue: ssaV,
		SmtValue: smtV,
	})
}

func (interp *Interpreter) translateValue(state *State, instr gossa.Value) (z3.Value, error) {
	locals := state.Locals

	value, err := gosmt.TranslateValue(interp.z3, instr, locals)
	if err != nil {
		return nil, err //nolint:wrapcheck // smt already provides a source-aware diagnostic.
	}

	return value, nil
}
