package interpreter

import (
	"fmt"

	"github.com/ebukreev/go-z3/z3"
	"github.com/vityaman-edu/gosvm/internal/event"
	"github.com/vityaman-edu/gosvm/internal/ssa"
	gossa "golang.org/x/tools/go/ssa"
)

func (interp *Interpreter) interpretPhi(state *State, instr *gossa.Phi) ([]*State, error) {
	edgeIndex := state.IP.EdgeIndex()

	if edgeIndex == -1 {
		return nil, ssa.Errorf("expected edgeIndex for Phi, got none", instr.Pos())
	}

	target := instr
	source := instr.Edges[edgeIndex]

	value, err := translateValue(state, source)
	if err != nil {
		return nil, fmt.Errorf("translate phi operand: %w", err)
	}

	interp.store(state, target, value)

	return nil, nil
}

func (interp *Interpreter) interpretDebugRef(_ *State, instr *gossa.DebugRef) ([]*State, error) {
	return nil, ssa.Errorf("DebugRef is not supported", instr.Pos())
}

func (interp *Interpreter) interpretBinOp(state *State, instr *gossa.BinOp) ([]*State, error) {
	return nil, interp.interpretValue(state, instr)
}

func (interp *Interpreter) interpretUnOp(state *State, instr *gossa.UnOp) ([]*State, error) {
	return nil, interp.interpretValue(state, instr)
}

func (interp *Interpreter) interpretValue(state *State, instr gossa.Value) error {
	value, err := translateValue(state, instr)
	if err != nil {
		return err
	}

	interp.store(state, instr, value)

	return nil
}

func (interp *Interpreter) store(state *State, ssaV gossa.Value, z3V z3.Value) {
	smtV := state.Store(ssaV, z3V)
	interp.Observer.OnLocalStore(event.LocalStoreEvent{
		Block:    state.Block(),
		SsaValue: ssaV,
		SmtValue: smtV,
	})
}

func translateValue(state *State, instr gossa.Value) (z3.Value, error) {
	locals := state.Locals

	value, err := state.Z3.TranslateValue(instr, locals)
	if err != nil {
		return nil, err //nolint:wrapcheck // smt already provides a source-aware diagnostic.
	}

	return value, nil
}
