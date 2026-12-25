package interpreter

import "github.com/vityaman-edu/gosvm/internal/state"

type (
	State            = state.State
	IP               = state.IP
	SsaEntryLogEntry = state.SsaEntryLogEntry
	SsaInstrLogEntry = state.SsaInstrLogEntry
)

func NewLocals() state.Locals {
	return state.NewLocals()
}

func Exit(pred *State) *State {
	return state.Exit(pred)
}
