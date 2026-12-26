package event

type NilObserver struct{}

func (NilObserver) OnTermination(TerminationEvent) {}
func (NilObserver) OnSsaBlock(SsaBlockEvent)       {}
func (NilObserver) OnSsaInstr(SsaInstrEvent)       {}
func (NilObserver) OnLocalStore(LocalStoreEvent)   {}
