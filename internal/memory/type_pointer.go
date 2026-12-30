package memory

import (
	gotypes "go/types"

	"github.com/ebukreev/go-z3/z3"
	"github.com/vityaman-edu/gosvm/internal/types"
)

func (bank *Bank) registerPointer(typ *gotypes.Pointer, key types.Key) error {
	err := bank.Register(typ.Elem())
	if err != nil {
		return err
	}

	bank.nils[key] = bank.allocatePtr("nil", key)

	dom := bank.z3.SortPtr(key)

	// TODO: remove undefined function, value is not needed, only sort
	undefined, err := bank.undefinedPointer(typ, key)
	if err != nil {
		return err
	}

	sort := bank.z3.Ctx.ArraySort(dom, undefined.Sort())
	bank.segments[key] = bank.z3.Ctx.FreshConst("seg_"+string(key), sort).(z3.Array)

	return nil
}

func (bank *Bank) allocatePointer(typ *gotypes.Pointer, key types.Key) (z3.Value, error) {
	ptr := bank.allocatePtr("alloc", key)

	null, err := bank.undefinedPointer(typ, key)
	if err != nil {
		return nil, err
	}

	if err := bank.Store(ptr, null); err != nil {
		return nil, err
	}

	return ptr, nil
}

func (bank *Bank) undefinedPointer(_ *gotypes.Pointer, key types.Key) (z3.Value, error) {
	elem, err := key.Elem()
	if err != nil {
		return nil, err
	}

	return bank.nils[elem], nil
}

func (bank *Bank) allocatePtr(name string, key types.Key) z3.Value {
	sort := bank.z3.SortPtr(key)
	ptr := bank.z3.Ctx.FreshConst(name, sort)
	bank.freshes[key] = append(bank.freshes[key], ptr)

	return ptr
}
