package state

import (
	"slices"

	"github.com/ebukreev/go-z3/z3"
	"github.com/vityaman-edu/gosvm/internal/smt"
	"golang.org/x/tools/go/ssa"
)

//nolint:govet // do not really care
type State struct {
	Caller   *State
	IP       IP
	Locals   Locals
	PC       z3.Bool // Path Condition
	Z3       *smt.Z3
	printSMT bool
}

func Entrypoint(entry *ssa.BasicBlock, solver *smt.Z3, printSMT bool) *State {
	return &State{
		Caller: nil,
		IP: IP{
			pred:       nil,
			this:       entry,
			instrIndex: 0,
		},
		Locals:   NewLocals(),
		PC:       solver.Bool(true),
		Z3:       solver,
		printSMT: printSMT,
	}
}

func Exit(pred *State) *State {
	exit := pred.Clone()
	exit.IP.pred = pred.IP.this
	exit.IP.this = nil

	return exit
}

func (state *State) IsExit() bool {
	return state.IP.this == nil
}

func (state *State) EdgeIndex() int {
	this := state.IP.this
	pred := state.IP.pred

	return slices.Index(this.Preds, pred)
}

func (state *State) Block() *ssa.BasicBlock {
	return state.IP.this
}

func (state *State) RemainingInstrs() []ssa.Instruction {
	block := state.Block()
	first := state.IP.instrIndex

	return block.Instrs[first:]
}

func (state *State) Succs() []*ssa.BasicBlock {
	return state.IP.this.Succs
}

func (state *State) Clone() *State {
	return &State{
		Caller:   state.Caller,
		IP:       state.IP,
		Locals:   state.Locals.Clone(),
		PC:       state.PC,
		Z3:       state.Z3,
		printSMT: state.printSMT,
	}
}

func (state *State) Store(ssaV ssa.Value, z3V z3.Value) {
	locals := state.Locals
	z3V = state.Z3.Simplify(z3V)
	locals[ssaV] = z3V
	state.LogEf(SmtLocalStoreLogEntry{Block: state.IP.this, SsaValue: ssaV, SmtValue: z3V})
}
