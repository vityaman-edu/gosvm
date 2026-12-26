package event

type SeqObserver struct {
	LHS Observer
	RHS Observer
}

func (o *SeqObserver) OnTermination(event TerminationEvent) {
	o.LHS.OnTermination(event)
	o.RHS.OnTermination(event)
}

func Seq(lhs, rhs Observer) *SeqObserver {
	return &SeqObserver{LHS: lhs, RHS: rhs}
}
