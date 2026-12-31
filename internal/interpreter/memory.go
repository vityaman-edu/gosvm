package interpreter

import (
	"fmt"
	gotypes "go/types"

	"github.com/ebukreev/go-z3/z3"
	"github.com/vityaman-edu/gosvm/internal/event"
	"github.com/vityaman-edu/gosvm/internal/memory"
	"github.com/vityaman-edu/gosvm/internal/types"
	gossa "golang.org/x/tools/go/ssa"
)

func (interp *Interpreter) interpretAlloc(state *State, instr *gossa.Alloc) []*State {
	err := state.Memory.Register(instr.Type())
	if err != nil {
		return interp.unsupported(state)
	}

	typ, ok := instr.Type().Underlying().(*gotypes.Pointer)
	if !ok {
		return interp.unsupported(state)
	}

	addr, err := state.Memory.Allocate(typ.Elem())
	if err != nil {
		return interp.unsupported(state)
	}

	interp.store(state, instr, addr)

	return interp.next(state)
}

func (interp *Interpreter) interpretLoad(state *State, instr *gossa.UnOp) []*State {
	err := state.Memory.Register(instr.X.Type())
	if err != nil {
		return interp.unsupported(state)
	}

	addr, err := interp.translateValue(state, instr.X)
	if err != nil {
		return interp.unsupported(state)
	}

	interp.interpretNilDeref(state, addr)

	val, err := state.Memory.Load(addr)
	if err != nil {
		return interp.unsupported(state)
	}

	interp.store(state, instr, val)

	return interp.next(state)
}

func (interp *Interpreter) interpretStore(state *State, instr *gossa.Store) []*State {
	err := state.Memory.Register(instr.Addr.Type())
	if err != nil {
		return interp.unsupported(state)
	}

	addr, err := interp.translateValue(state, instr.Addr)
	if err != nil {
		return interp.unsupported(state)
	}

	interp.interpretNilDeref(state, addr)

	val, err := interp.translateValue(state, instr.Val)
	if err != nil {
		return interp.unsupported(state)
	}

	err = state.Memory.Store(addr, val)
	if err != nil {
		return interp.unsupported(state)
	}

	interp.observer.OnMemoryStore(event.MemoryStoreEvent{
		Block:    state.Block(),
		SmtAddr:  addr,
		SmtValue: val,
	})

	return interp.next(state)
}

func (interp *Interpreter) interpretExtract(state *State, _ *gossa.Extract) []*State {
	return interp.unsupported(state)
}

func (interp *Interpreter) interpretField(state *State, _ *gossa.Field) []*State {
	return interp.unsupported(state)
}

func (interp *Interpreter) interpretFieldAddr(state *State, instr *gossa.FieldAddr) []*State {
	err := state.Memory.Register(instr.X.Type())
	if err != nil {
		return interp.unsupported(state)
	}

	structT, ok := instr.X.Type().Underlying().(*gotypes.Pointer).Elem().(*gotypes.Named).Underlying().(*gotypes.Struct)
	if !ok {
		return interp.unsupported(state)
	}

	field := structT.Field(instr.Field)

	structP, err := interp.translateValue(state, instr.X)
	if err != nil {
		return interp.unsupported(state)
	}

	interp.interpretNilDeref(state, structP)

	fieldP, err := state.Memory.FieldAddr(structP, memory.FieldName(field.Name()))
	if err != nil {
		return interp.unsupported(state)
	}

	interp.store(state, instr, fieldP)

	return interp.next(state)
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

func (interp *Interpreter) interpretNilDeref(state *State, ptr z3.Value) {
	key, err := types.PtrKey(ptr)
	if err != nil {
		return
	}

	null, err := state.Memory.Nil(key)
	if err != nil {
		return
	}

	deref := state.Clone(ReasonNil)

	lhs, isUninterpreted := ptr.(z3.Uninterpreted)
	if !isUninterpreted {
		panic(fmt.Sprintf("nil deref: expected uninterpreted pointer, got %s", ptr.Sort()))
	}

	rhs, ok := null.(z3.Uninterpreted)
	if !ok {
		panic(fmt.Sprintf("nil deref: expected uninterpreted nil, got %s", null.Sort()))
	}

	deref.PC = interp.z3.Simplify(deref.PC.And(lhs.Eq(rhs)))

	if !interp.z3.IsMaybeSAT(deref.Condition()) {
		return
	}

	interp.observer.OnTermination(event.TerminationEvent{
		State: deref,
		Kind:  event.TerminationPanic,
	})
}
