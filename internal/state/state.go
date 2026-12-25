package state

import (
	"maps"

	"github.com/ebukreev/go-z3/z3"
	"github.com/vityaman-edu/gosvm/internal/smt"
	"golang.org/x/tools/go/ssa"
)

//nolint:govet // do not really care
type State struct {
	Caller   *State
	IP       IP
	Locals   map[ssa.Value]z3.Value
	PC       z3.Bool // Path Condition
	Z3       *smt.Z3
	PrintSMT bool
}

func Entrypoint(entry *ssa.BasicBlock, solver *smt.Z3, printSMT bool) *State {
	return &State{
		Caller: nil,
		IP: IP{
			Block:      Block{Pred: nil, This: entry},
			InstrIndex: 0,
		},
		Locals:   make(map[ssa.Value]z3.Value),
		PC:       solver.Bool(true),
		Z3:       solver,
		PrintSMT: printSMT,
	}
}

func (state *State) Clone() State {
	return State{
		Caller:   state.Caller,
		IP:       state.IP,
		Locals:   maps.Clone(state.Locals),
		PC:       state.PC,
		Z3:       state.Z3,
		PrintSMT: state.PrintSMT,
	}
}

func (state *State) ShallowClone() State {
	return *state
}

func (state *State) Store(ssaV ssa.Value, z3V z3.Value) {
	locals := state.Locals
	z3V = state.Z3.Simplify(z3V)
	locals[ssaV] = z3V
	state.LogEf(SmtLocalStoreLogEntry{Block: state.IP.Block.This, SsaValue: ssaV, SmtValue: z3V})
}
