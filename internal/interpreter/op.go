package interpreter

import (
	"fmt"

	"github.com/ebukreev/go-z3/z3"
	"github.com/vityaman-edu/gosvm/internal/ssa"
	gossa "golang.org/x/tools/go/ssa"
)

func interpretPhi(state *State, instr *gossa.Phi) ([]State, error) {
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

	state.Store(target, value)

	return nil, nil
}

func interpretDebugRef(_ *State, instr *gossa.DebugRef) ([]State, error) {
	return nil, ssa.Errorf("DebugRef is not supported", instr.Pos())
}

func interpretBinOp(state *State, instr *gossa.BinOp) ([]State, error) {
	return nil, interpretValue(state, instr)
}

func interpretUnOp(state *State, instr *gossa.UnOp) ([]State, error) {
	return nil, interpretValue(state, instr)
}

func interpretValue(state *State, instr gossa.Value) error {
	value, err := translateValue(state, instr)
	if err != nil {
		return err
	}

	state.Store(instr, value)

	return nil
}

func translateValue(state *State, instr gossa.Value) (z3.Value, error) {
	locals := state.Locals

	value, err := state.Z3.TranslateValue(instr, locals)
	if err != nil {
		return nil, err //nolint:wrapcheck // smt already provides a source-aware diagnostic.
	}

	return value, nil
}
