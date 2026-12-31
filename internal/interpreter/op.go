package interpreter

import (
	"go/token"

	"github.com/ebukreev/go-z3/z3"
	"github.com/vityaman-edu/gosvm/internal/types"
	gossa "golang.org/x/tools/go/ssa"
)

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
	if err := interp.tryResolveNil(state, instr); err != nil {
		return nil, err //nolint:wrapcheck // memory already provides a source-aware diagnostic.
	}

	locals := state.Locals

	value, err := interp.z3.TranslateValue(instr, locals)
	if err != nil {
		return nil, err //nolint:wrapcheck // smt already provides a source-aware diagnostic.
	}

	return value, nil
}

func (interp *Interpreter) tryResolveNil(state *State, instr gossa.Value) error {
	literal, ok := instr.(*gossa.Const)
	if !ok || !literal.IsNil() {
		return nil
	}

	if _, ok := state.Locals.Get(literal); ok {
		return nil
	}

	key, err := types.ToKey(literal.Type())
	if err != nil {
		return err //nolint:wrapcheck // types already provides a source-aware diagnostic.
	}

	elem, err := key.Elem()
	if err != nil {
		return err //nolint:wrapcheck // types already provides a source-aware diagnostic.
	}

	if err := state.Memory.Register(literal.Type()); err != nil {
		return err //nolint:wrapcheck // memory already provides a source-aware diagnostic.
	}

	null, err := state.Memory.Nil(elem)
	if err != nil {
		return err //nolint:wrapcheck // memory already provides a source-aware diagnostic.
	}

	state.Locals.Set(literal, null)

	return nil
}
