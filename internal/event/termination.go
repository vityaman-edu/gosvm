package event

import "github.com/vityaman-edu/gosvm/internal/state"

type TerminationKind int

const (
	TerminationExit TerminationKind = iota
	TerminationPanic
	TerminationUnsupported
	TerminationUnsat
	TerminationInterrupted
)

type TerminationEvent struct {
	State *state.State
	Kind  TerminationKind
}
