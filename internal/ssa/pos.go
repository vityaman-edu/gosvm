package ssa

import (
	"go/token"

	"golang.org/x/tools/go/ssa"
)

func InstrPos(fileSet *token.FileSet, instr ssa.Instruction) token.Position {
	if instr == nil {
		return fileSet.Position(token.NoPos)
	}

	if _, ok := instr.(*ssa.Phi); ok {
		return fileSet.Position(token.NoPos)
	}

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
		return InstrPos(fileSet, FirstStepInstr(jump.Block().Succs[0]))
	}

	return fileSet.Position(token.NoPos)
}

//nolint:gocritic // nonamedreturns forbids the names that unnamedResult asks for.
func InstrsPosRange(fileSet *token.FileSet, instrs []ssa.Instruction) (token.Position, token.Position) {
	var start, end token.Position

	for _, instr := range instrs {
		pos := InstrPos(fileSet, instr)
		if !pos.IsValid() {
			continue
		}

		if !start.IsValid() {
			start = pos
		}

		end = pos
	}

	return start, end
}

//nolint:ireturn // no other way
func FirstStepInstr(block *ssa.BasicBlock) ssa.Instruction {
	for _, instr := range block.Instrs {
		switch instr.(type) {
		case *ssa.Phi, *ssa.Jump:
		default:
			return instr
		}
	}

	return nil
}
