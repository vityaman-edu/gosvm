package interpreter

import (
	"github.com/vityaman-edu/gosvm/internal/event"
	"github.com/vityaman-edu/gosvm/internal/state"
)

type (
	State    = state.State
	IP       = state.IP
	Observer = event.Observer
)

func NewLocals() state.Locals {
	return state.NewLocals()
}

func Exit(pred *State) *State {
	return state.Exit(pred)
}
