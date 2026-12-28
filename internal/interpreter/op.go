package interpreter

import (
	"go/token"

	"github.com/ebukreev/go-z3/z3"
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
	if instr.Op == token.MUL { // dereference
		return interp.interpretLoad(state, instr)
	}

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

func (interp *Interpreter) translateValue(state *State, instr gossa.Value) (z3.Value, error) {
	locals := state.Locals

	value, err := interp.z3.TranslateValue(instr, locals)
	if err != nil {
		return nil, err //nolint:wrapcheck // smt already provides a source-aware diagnostic.
	}

	return value, nil
}
