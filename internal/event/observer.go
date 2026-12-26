package event

type Observer interface {
	OnTermination(event TerminationEvent)
}
