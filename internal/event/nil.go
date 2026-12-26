package event

type NilObserver struct{}

func (NilObserver) OnTermination(TerminationEvent) {}
