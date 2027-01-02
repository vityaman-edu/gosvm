package memory

import (
	"fmt"

	"github.com/ebukreev/go-z3/z3"
	"github.com/vityaman-edu/gosvm/internal/types"
)

type Fork struct {
	Memory *Bank
	Value  z3.Value
}

type Forks []Fork

func (bank *Bank) fork() Fork {
	return Fork{Memory: bank, Value: nil}
}

func (bank *Bank) split(ptr z3.Value, key types.Key) (Forks, error) {
	typ, found := bank.typs[key]
	if !found {
		return nil, fmt.Errorf("fork: %w %s", ErrNoTypeFor, key)
	}

	isLazy, err := bank.lazy(ptr)
	if err != nil {
		return nil, err
	}

	eager, err := bank.branch(isLazy.Not())
	if err != nil {
		return nil, err
	}

	lazy, err := bank.branch(isLazy)
	if err != nil {
		return nil, err
	}

	fresh, err := lazy.allocateLazy(typ, key)
	if err != nil {
		return nil, err
	}

	err = lazy.assumeEq(ptr, fresh)
	if err != nil {
		return nil, err
	}

	return prune(eager.fork(), lazy.fork()), nil
}

func (bank *Bank) branch(fact z3.Bool) (*Bank, error) {
	forked := bank.Clone()

	err := forked.assume(fact)
	if err != nil {
		return nil, err
	}

	return forked, nil
}

func prune(forks ...Fork) Forks {
	kept := make(Forks, 0, len(forks))

	for _, fork := range forks {
		if fork.Memory.z3.IsMaybeSAT(fork.Memory.Condition()) {
			kept = append(kept, fork)
		}
	}

	return kept
}
