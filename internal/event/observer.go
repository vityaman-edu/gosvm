package event

type Observer interface {
	OnTermination(event TerminationEvent)
	OnSsaBlock(event SsaBlockEvent)
	OnSsaInstr(event SsaInstrEvent)
	OnLocalStore(event LocalStoreEvent)
	OnMemoryStore(event MemoryStoreEvent)
}
