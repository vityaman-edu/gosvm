package interpreter

import (
	"github.com/vityaman-edu/gosvm/internal/event"
	"github.com/vityaman-edu/gosvm/internal/state"
)

type (
	State    = state.State
	IP       = state.IP
	Observer = event.Observer
	Reason   = state.Reason
)

const (
	ReasonBegin  = state.ReasonBegin
	ReasonEnd    = state.ReasonEnd
	ReasonJump   = state.ReasonJump
	ReasonThen   = state.ReasonThen
	ReasonElse   = state.ReasonElse
	ReasonCall   = state.ReasonCall
	ReasonReturn = state.ReasonReturn
	ReasonNil    = state.ReasonNil
	ReasonMemory = state.ReasonMemory
)

func NewLocals() state.Locals {
	return state.NewLocals()
}
