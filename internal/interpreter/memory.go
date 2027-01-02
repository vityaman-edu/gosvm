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

	forks, err := state.Memory.Load(addr)
	if err != nil {
		return interp.unsupported(state)
	}

	return interp.forked(state, forks, func(s *State, val z3.Value) {
		interp.store(s, instr, val)
	})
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

	val, err := interp.translateValue(state, instr.Val)
	if err != nil {
		return interp.unsupported(state)
	}

	interp.interpretNilDeref(state, addr)

	forks, err := state.Memory.Store(addr, val)
	if err != nil {
		return interp.unsupported(state)
	}

	return interp.forked(state, forks, func(s *State, _ z3.Value) {
		interp.observer.OnMemoryStore(event.MemoryStoreEvent{
			Block:    s.Block(),
			SmtAddr:  addr,
			SmtValue: val,
		})
	})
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

	forks, err := state.Memory.FieldAddr(structP, memory.FieldName(field.Name()))
	if err != nil {
		return interp.unsupported(state)
	}

	return interp.forked(state, forks, func(s *State, fieldP z3.Value) {
		interp.store(s, instr, fieldP)
	})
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
		panic(fmt.Sprintf("nil deref: got %s", err))
	}

	null, err := state.Memory.Nil(key)
	if err != nil {
		panic(fmt.Sprintf("nil deref: got %s", err))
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

	isNil := lhs.Eq(rhs)

	deref.PC = interp.z3.Simplify(deref.PC.And(isNil))

	if !interp.z3.IsMaybeSAT(deref.Condition()) {
		return
	}

	interp.observer.OnTermination(event.TerminationEvent{
		State: deref,
		Kind:  event.TerminationPanic,
	})

	state.PC = interp.z3.Simplify(state.PC.And(isNil.Not()))
}

func (interp *Interpreter) forked(
	state *State,
	forks memory.Forks,
	act func(*State, z3.Value),
) []*State {
	nexts := make([]*State, 0, len(forks))

	for _, fork := range forks {
		forked := state.CloneWithMemory(ReasonMemory, fork.Memory)

		if !interp.z3.IsMaybeSAT(forked.Condition()) {
			continue
		}

		act(forked, fork.Value)

		nexts = append(nexts, interp.next(forked)...)
	}

	return nexts
}
