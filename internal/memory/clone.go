package memory

import (
	gotypes "go/types"

	"github.com/ebukreev/go-z3/z3"
	"github.com/vityaman-edu/gosvm/internal/types"
)

func (bank *Bank) Copy(typ gotypes.Type, src z3.Value) (Forks, error) {
	key, err := bank.typeKey(typ)
	if err != nil {
		return nil, err
	}

	forks, err := bank.split(src, key)
	if err != nil {
		return nil, err
	}

	cloned := make(Forks, 0, len(forks))

	for _, fork := range forks {
		xs, err := fork.clone(typ.Underlying(), key, src)
		if err != nil {
			return nil, err
		}

		cloned = append(cloned, xs...)
	}

	return cloned, nil
}

func (fork Fork) clone(typ gotypes.Type, key types.Key, src z3.Value) (Forks, error) {
	if structure, ok := typ.(*gotypes.Struct); ok {
		return fork.Memory.cloneStruct(structure, key, src)
	}

	forks, err := fork.load(typ, key, src)
	if err != nil {
		return nil, err
	}

	for idx := range forks {
		dst, err := forks[idx].Memory.allocate(typ, key)
		if err != nil {
			return nil, err
		}

		err = forks[idx].Memory.storeEager(dst, forks[idx].Value)
		if err != nil {
			return nil, err
		}

		forks[idx].Value = dst
	}

	return forks, nil
}
