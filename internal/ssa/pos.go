package ssa

import (
	"go/token"

	"golang.org/x/tools/go/ssa"
)

func InstrPos(fileSet *token.FileSet, instr ssa.Instruction) token.Position {
	if pos := fileSet.Position(instr.Pos()); pos.IsValid() {
		return pos
	}

	for _, rand := range instr.Operands(nil) {
		if *rand == nil {
			continue
		}

		if pos := fileSet.Position((*rand).Pos()); pos.IsValid() {
			return pos
		}
	}

	if jump, ok := instr.(*ssa.Jump); ok {
		target := jump.Block().Succs[0].Instrs[0]

		return fileSet.Position(target.Pos())
	}

	return fileSet.Position(token.NoPos)
}
