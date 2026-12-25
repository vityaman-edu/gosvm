package interpreter

import "github.com/vityaman-edu/gosvm/internal/state"

type (
	State            = state.State
	IP               = state.IP
	SsaEntryLogEntry = state.SsaEntryLogEntry
	SsaInstrLogEntry = state.SsaInstrLogEntry
)

func Exit(pred *State) *State {
	return state.Exit(pred)
}
