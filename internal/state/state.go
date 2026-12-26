package state

import (
	"github.com/ebukreev/go-z3/z3"
	"github.com/vityaman-edu/gosvm/internal/smt"
	"golang.org/x/tools/go/ssa"
)

//nolint:govet // do not really care
type State struct {
	Parent *State
	Caller *State
	Reason Reason
	IP     IP
	Locals Locals
	PC     z3.Bool // Path Condition
	Z3     *smt.Z3
}

func Entrypoint(entry *ssa.BasicBlock, solver *smt.Z3) *State {
	return &State{
		Parent: nil,
		Caller: nil,
		Reason: ReasonBegin,
		IP: IP{
			pred:       nil,
			this:       entry,
			instrIndex: 0,
		},
		Locals: NewLocals(),
		PC:     solver.Bool(true),
		Z3:     solver,
	}
}

func (state *State) GoTo(block *ssa.BasicBlock) {
	state.IP.goTo(block)
}

func (state *State) Block() *ssa.BasicBlock {
	return state.IP.this
}

func (state *State) RemainingInstrs() []ssa.Instruction {
	block := state.Block()
	first := state.IP.instrIndex

	return block.Instrs[first:]
}

func (state *State) ExecutedInstrs() []ssa.Instruction {
	block := state.Block()
	last := state.IP.instrIndex

	return block.Instrs[:last+1]
}

func (state *State) Succs() []*ssa.BasicBlock {
	return state.IP.this.Succs
}

func (state *State) Clone(reason Reason) *State {
	return &State{
		Parent: state,
		Caller: state.Caller,
		Reason: reason,
		IP:     state.IP,
		Locals: state.Locals.Clone(),
		PC:     state.PC,
		Z3:     state.Z3,
	}
}

func (state *State) Store(ssaV ssa.Value, z3V z3.Value) z3.Value {
	z3V = state.Z3.Simplify(z3V)
	state.Locals[ssaV] = z3V

	return z3V
}
