package svm

import (
	"fmt"
	"go/token"
	"os"

	"github.com/vityaman-edu/gosvm/internal/event"
)

type LogObserver struct {
	f *token.FileSet
}

func (o *LogObserver) OnTermination(e event.TerminationEvent) {
	logf("terminated as %s path", toString(e.Kind))
	o.logPath(e.State)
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
	for n := state; n != nil; n = n.Pred {
		o.logState(state)
	}
}

func (o *LogObserver) logState(state *State) {
	if state.IsExit() {
		logff("<exit>")

		return
	}

	fun := state.Block().Parent().String()
	pos := o.f.Position(state.IP.Instr().Pos())

	if !pos.IsValid() {
		logff("<unknown> (%s)", fun)

		return
	}

	logff("%s:%s (%s)", pos.Filename, pos.Line, fun)
}

func logff(format string, a ...any) {
	logf("  "+format, a...)
}

func logf(format string, a ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", a...)
}
