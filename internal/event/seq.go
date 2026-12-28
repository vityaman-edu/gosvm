package event

type SeqObserver struct {
	LHS Observer
	RHS Observer
}

func (o *SeqObserver) OnTermination(event TerminationEvent) {
	o.LHS.OnTermination(event)
	o.RHS.OnTermination(event)
}

func (o *SeqObserver) OnSsaBlock(event SsaBlockEvent) {
	o.LHS.OnSsaBlock(event)
	o.RHS.OnSsaBlock(event)
}

func (o *SeqObserver) OnSsaInstr(event SsaInstrEvent) {
	o.LHS.OnSsaInstr(event)
	o.RHS.OnSsaInstr(event)
}

func (o *SeqObserver) OnLocalStore(event LocalStoreEvent) {
	o.LHS.OnLocalStore(event)
	o.RHS.OnLocalStore(event)
}

func (o *SeqObserver) OnMemoryStore(event MemoryStoreEvent) {
	o.LHS.OnMemoryStore(event)
	o.RHS.OnMemoryStore(event)
}

func Seq(lhs, rhs Observer) *SeqObserver {
	return &SeqObserver{LHS: lhs, RHS: rhs}
}
