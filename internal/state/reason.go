package state

type Reason int

const (
	ReasonBegin Reason = iota
	ReasonEnd
	ReasonJump
	ReasonThen
	ReasonElse
	ReasonCall
	ReasonReturn
	ReasonNil
	ReasonMemory
)

func (r Reason) String() string {
	switch r {
	case ReasonBegin:
		return "[begin ]"
	case ReasonEnd:
		return "[end   ]"
	case ReasonJump:
		return "[jump  ]"
	case ReasonThen:
		return "[then  ]"
	case ReasonElse:
		return "[else  ]"
	case ReasonCall:
		return "[call  ]"
	case ReasonReturn:
		return "[return]"
	case ReasonNil:
		return "[nil   ]"
	case ReasonMemory:
		return "[memory]"
	}

	panic("unsupported reason")
}
