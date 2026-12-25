package state

import (
	"maps"

	"github.com/ebukreev/go-z3/z3"
	"github.com/vityaman-edu/gosvm/internal/smt"
	"golang.org/x/tools/go/ssa"
)

type Block struct {
	Pred *ssa.BasicBlock
	This *ssa.BasicBlock
}

type ProgramCounter struct {
	Block      Block
	InstrIndex int
}

//nolint:govet // do not really care
type ExecutionContext struct {
	Caller        *ExecutionContext
	PC            ProgramCounter
	Locals        map[ssa.Value]z3.Value
	PathCondition z3.Bool
	Z3            *smt.Z3
	PrintSMT      bool
}

func (pc *ProgramCounter) GoTo(this *ssa.BasicBlock) {
	pc.Block = Block{Pred: pc.Block.This, This: this}
	pc.InstrIndex = 0
}

//nolint:ireturn // no other way
func (pc *ProgramCounter) Instr() ssa.Instruction {
	return pc.Block.This.Instrs[pc.InstrIndex]
}

func (ctx *ExecutionContext) Clone() ExecutionContext {
	return ExecutionContext{
		Caller:        ctx.Caller,
		PC:            ctx.PC,
		Locals:        maps.Clone(ctx.Locals),
		PathCondition: ctx.PathCondition,
		Z3:            ctx.Z3,
		PrintSMT:      ctx.PrintSMT,
	}
}

func (ctx *ExecutionContext) ShallowClone() ExecutionContext {
	return *ctx
}

func (ctx *ExecutionContext) Store(ssaV ssa.Value, z3V z3.Value) {
	locals := ctx.Locals
	z3V = ctx.Z3.Simplify(z3V)
	locals[ssaV] = z3V
	ctx.LogEf(SmtLocalStoreLogEntry{Block: ctx.PC.Block.This, SsaValue: ssaV, SmtValue: z3V})
}
