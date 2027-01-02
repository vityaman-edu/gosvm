package state

import (
	"github.com/ebukreev/go-z3/z3"
	"github.com/vityaman-edu/gosvm/internal/memory"
	"github.com/vityaman-edu/gosvm/internal/types"
	"golang.org/x/tools/go/ssa"
)

//nolint:govet // do not really care
type State struct {
	Parent *State
	Caller *State
	Reason Reason
	IP     IP
	Locals Locals
	Memory *Memory
	PC     z3.Bool // Path Condition
}

func Entrypoint(entry *ssa.BasicBlock, solver *types.Z3) *State {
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
		Memory: memory.New(solver),
		PC:     solver.Bool(true),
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

func (state *State) Condition() z3.Bool {
	return state.PC.And(state.Memory.Condition())
}

func (state *State) Clone(reason Reason) *State {
	return state.CloneWithMemory(reason, state.Memory.Clone())
}

func (state *State) CloneWithMemory(reason Reason, forked *Memory) *State {
	return &State{
		Parent: state,
		Caller: state.Caller,
		Reason: reason,
		IP:     state.IP,
		Locals: state.Locals.Clone(),
		Memory: forked,
		PC:     state.PC,
	}
}
