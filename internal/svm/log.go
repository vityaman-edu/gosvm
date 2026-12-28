package svm

import (
	"bytes"
	"fmt"
	"go/token"
	"hash/crc32"
	"os"
	"strconv"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/formatters"
	"github.com/vityaman-edu/gosvm/internal/event"
	"github.com/vityaman-edu/gosvm/internal/fancy"
	"github.com/vityaman-edu/gosvm/internal/smt"
	"github.com/vityaman-edu/gosvm/internal/ssa"
	gossa "golang.org/x/tools/go/ssa"
)

type LogConfig struct {
	PrintSMT             bool
	PrintPath            bool
	PrintInterruptedPath bool
}

type LogObserver struct {
	f    *token.FileSet
	conf LogConfig
}

//nolint:gochecknoglobals // Render the constant trace prefixes once.
var (
	ssaLogPrefix = chromaLogPrefix("SSA:", chroma.GenericInserted)
	smtLogPrefix = chromaLogPrefix("SMT:", chroma.Keyword)
)

var _ event.Observer = (*LogObserver)(nil)

func (o *LogObserver) OnTermination(termination event.TerminationEvent) {
	kind := termination.Kind

	if !o.conf.PrintPath && kind != event.TerminationInterrupted ||
		!o.conf.PrintInterruptedPath && kind == event.TerminationInterrupted {
		return
	}

	logf("terminated as %s path", toString(termination.Kind))
	o.logPath(termination.State)
}

func (o *LogObserver) OnSsaBlock(block event.SsaBlockEvent) {
	if !o.conf.PrintSMT {
		return
	}

	var message bytes.Buffer

	message.WriteString(ssaLogPrefix)
	message.WriteString(" path ")
	writeLogChroma(&message, smt.Value{Z3: block.PathCondition})

	logBlock(block.Block, message.String())
}

func (o *LogObserver) OnSsaInstr(instr event.SsaInstrEvent) {
	if !o.conf.PrintSMT {
		return
	}

	var message bytes.Buffer

	message.WriteString(ssaLogPrefix)
	message.WriteByte(' ')

	if value, ok := instr.Instr.(gossa.Value); ok {
		writeLogChroma(&message, ssa.Value{Go: value})
		message.WriteString(" = ")
	}

	_, err := fancy.WriteChroma(&message, instr.Instr, lexTraceInstruction)
	if err != nil {
		fmt.Fprintf(&message, "<%v>", err)
	}

	logBlock(instr.Block, message.String())
}

func (o *LogObserver) OnLocalStore(store event.LocalStoreEvent) {
	o.onStore(store.Block, ssa.Value{Go: store.SsaValue}, smt.Value{Z3: store.SmtValue})
}

func (o *LogObserver) OnMemoryStore(store event.MemoryStoreEvent) {
	o.onStore(store.Block, smt.Value{Z3: store.SmtAddr}, smt.Value{Z3: store.SmtValue})
}

func (o *LogObserver) onStore(block *gossa.BasicBlock, target, source fancy.ChromaWriter) {
	if !o.conf.PrintSMT {
		return
	}

	var message bytes.Buffer

	message.WriteString(smtLogPrefix)
	message.WriteByte(' ')
	writeLogChroma(&message, target)
	message.WriteString(" <- ")
	writeLogChroma(&message, source)

	logBlock(block, message.String())
}

func toString(k event.TerminationKind) string {
	switch k {
	case event.TerminationExit:
		return "exit"
	case event.TerminationPanic:
		return "panic"
	case event.TerminationUnsupported:
		return "unsupported"
	case event.TerminationUnsat:
		return "unsat"
	case event.TerminationInterrupted:
		return "interrupted"
	default:
		panic("unsupported termination kind")
	}
}

func (o *LogObserver) logPath(state *State) {
	const maxPathLength = 1024 * 1024

	limit := maxPathLength

	o.logTrans(state, nil)

	for n := state; n != nil && 0 < limit; n = n.Parent {
		o.logTrans(n.Parent, n)

		limit--
	}

	if limit == 0 {
		panic("too long path")
	}
}

func (o *LogObserver) logTrans(src, dst *State) {
	reason := ReasonEnd
	if dst != nil {
		reason = dst.Reason
	}

	logff(
		"%s %s -> %s",
		reason,
		o.statePos(src, suspendedPos, "<entry>"),
		o.statePos(dst, entryPos, "<exit>"))
}

func suspendedPos(state *State, fileSet *token.FileSet) token.Position {
	_, end := ssa.InstrsPosRange(fileSet, state.ExecutedInstrs())

	return end
}

func entryPos(state *State, fileSet *token.FileSet) token.Position {
	start, _ := ssa.InstrsPosRange(fileSet, state.Block().Instrs)

	return start
}

func (o *LogObserver) statePos(
	state *State,
	pos func(*State, *token.FileSet) token.Position,
	nilLabel string,
) string {
	if state == nil {
		return nilLabel
	}

	fun := state.Block().Parent().Name()
	position := pos(state, o.f)

	if !position.IsValid() {
		return fmt.Sprintf("<unknown> (%s)", fun)
	}

	return fmt.Sprintf("%s:%d (%s)", position.Filename, position.Line, fun)
}

func lexTraceInstruction(instr gossa.Instruction) (chroma.Iterator, error) {
	tokens, err := ssa.LexInstruction(instr)
	if err != nil {
		return nil, err //nolint:wrapcheck // LexInstruction already provides error context.
	}

	function := instr.Parent()

	return func() chroma.Token {
		tok := tokens()
		if tok.Type != chroma.NameLabel || function == nil {
			return tok
		}

		index, err := strconv.Atoi(tok.Value)
		if err == nil && index >= 0 && index < len(function.Blocks) {
			tok.Value = blockName(function.Blocks[index])
		}

		return tok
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

	logf("\x1b[38;2;%d;%d;%dm%s\x1b[0m:\t%s", red, green, blue, name, message)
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

func logff(format string, a ...any) {
	logf("  "+format, a...)
}

func logf(format string, a ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", a...)
}
