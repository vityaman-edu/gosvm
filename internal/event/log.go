package event

import (
	"github.com/ebukreev/go-z3/z3"
	gossa "golang.org/x/tools/go/ssa"
)

type SsaBlockEvent struct {
	Block         *gossa.BasicBlock
	PathCondition z3.Bool
}

type SsaInstrEvent struct {
	Block *gossa.BasicBlock
	Instr gossa.Instruction
}

type LocalStoreEvent struct {
	Block    *gossa.BasicBlock
	SsaValue gossa.Value
	SmtValue z3.Value
}

type MemoryStoreEvent struct {
	Block    *gossa.BasicBlock
	SmtAddr  z3.Value
	SmtValue z3.Value
}
