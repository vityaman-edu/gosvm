package interpreter

import (
	"bytes"
	"fmt"
	"hash/crc32"
	"os"
	"strconv"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/formatters"
	"github.com/ebukreev/go-z3/z3"
	"github.com/vityaman-edu/gosvm/internal/fancy"
	"github.com/vityaman-edu/gosvm/internal/smt"
	"github.com/vityaman-edu/gosvm/internal/ssa"
	gossa "golang.org/x/tools/go/ssa"
)

type SsaEntryLogEntry struct {
	Block         *gossa.BasicBlock
	PathCondition z3.Bool
}

type SsaInstrLogEntry struct {
	Block *gossa.BasicBlock
	Instr gossa.Instruction
}

type SmtLocalStoreLogEntry struct {
	Block    *gossa.BasicBlock
	SsaValue gossa.Value
	SmtValue z3.Value
}

//nolint:gochecknoglobals // Render the constant trace prefixes once.
var (
	ssaLogPrefix = chromaLogPrefix("SSA:", chroma.GenericInserted)
	smtLogPrefix = chromaLogPrefix("SMT:", chroma.Keyword)
)

func Logf(format string, a ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", a...)
}

func (interp *Interpreter) LogEf(entry any) {
	if !interp.PrintSMT {
		return
	}

	var message bytes.Buffer

	var block *gossa.BasicBlock

	switch entry := entry.(type) {
	case SsaEntryLogEntry:
		block = entry.Block

		message.WriteString(ssaLogPrefix)
		message.WriteString(" path ")
		writeLogChroma(&message, smt.Value{Z3: entry.PathCondition})
	case SsaInstrLogEntry:
		block = entry.Block

		message.WriteString(ssaLogPrefix)
		message.WriteByte(' ')

		if value, ok := entry.Instr.(gossa.Value); ok {
			writeLogChroma(&message, ssa.Value{Go: value})
			message.WriteString(" = ")
		}

		_, err := fancy.WriteChroma(&message, entry.Instr, lexTraceInstruction)
		if err != nil {
			fmt.Fprintf(&message, "<%v>", err)
		}
	case SmtLocalStoreLogEntry:
		block = entry.Block

		message.WriteString(smtLogPrefix)
		message.WriteByte(' ')
		writeLogChroma(&message, ssa.Value{Go: entry.SsaValue})
		message.WriteString(" <- ")
		writeLogChroma(&message, smt.Value{Z3: entry.SmtValue})
	default:
		return
	}

	logBlock(block, message.String())
}

func lexTraceInstruction(instr gossa.Instruction) (chroma.Iterator, error) {
	tokens, err := ssa.LexInstruction(instr)
	if err != nil {
		return nil, err //nolint:wrapcheck // LexInstruction already provides error context.
	}

	function := instr.Parent()

	return func() chroma.Token {
		token := tokens()
		if token.Type != chroma.NameLabel || function == nil {
			return token
		}

		index, err := strconv.Atoi(token.Value)
		if err == nil && index >= 0 && index < len(function.Blocks) {
			token.Value = blockName(function.Blocks[index])
		}

		return token
	}, nil
}

func logBlock(block *gossa.BasicBlock, message string) {
	name := blockName(block)

	// Keep each RGB channel at or above 96.
	const (
		brightBits  = 0x606060
		channelMask = 0xff
		redShift    = 16
		greenShift  = 8
	)

	color := crc32.ChecksumIEEE([]byte(name)) | brightBits
	red := color >> redShift & channelMask
	green := color >> greenShift & channelMask
	blue := color & channelMask

	Logf("\x1b[38;2;%d;%d;%dm%s\x1b[0m:\t%s", red, green, blue, name, message)
}

func blockName(block *gossa.BasicBlock) string {
	return block.Parent().Name() + ":" + block.String()
}

func chromaLogPrefix(prefix string, kind chroma.TokenType) string {
	var output bytes.Buffer

	tokens := chroma.Literator(chroma.Token{Type: kind, Value: prefix})

	err := formatters.TTY16m.Format(&output, fancy.TerminalStyle(), tokens)
	if err != nil {
		return prefix
	}

	return output.String()
}

func writeLogChroma(message *bytes.Buffer, value fancy.ChromaWriter) {
	_, err := value.ChromaWriteTo(message)
	if err != nil {
		fmt.Fprintf(message, "<%v>", err)
	}
}
