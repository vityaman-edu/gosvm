package state

import (
	"maps"

	"github.com/ebukreev/go-z3/z3"
	"github.com/vityaman-edu/gosvm/internal/smt"
	"golang.org/x/tools/go/ssa"
)

//nolint:govet // do not really care
type ExecutionContext struct {
	Caller   *ExecutionContext
	IP       IP
	Locals   map[ssa.Value]z3.Value
	PC       z3.Bool // Path Condition
	Z3       *smt.Z3
	PrintSMT bool
}

func (ctx *ExecutionContext) Clone() ExecutionContext {
	return ExecutionContext{
		Caller:   ctx.Caller,
		IP:       ctx.IP,
		Locals:   maps.Clone(ctx.Locals),
		PC:       ctx.PC,
		Z3:       ctx.Z3,
		PrintSMT: ctx.PrintSMT,
	}
}

func (ctx *ExecutionContext) ShallowClone() ExecutionContext {
	return *ctx
}

func (ctx *ExecutionContext) Store(ssaV ssa.Value, z3V z3.Value) {
	locals := ctx.Locals
	z3V = ctx.Z3.Simplify(z3V)
	locals[ssaV] = z3V
	ctx.LogEf(SmtLocalStoreLogEntry{Block: ctx.IP.Block.This, SsaValue: ssaV, SmtValue: z3V})
}
