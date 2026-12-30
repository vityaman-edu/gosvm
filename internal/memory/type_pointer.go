package memory

import (
	gotypes "go/types"

	"github.com/ebukreev/go-z3/z3"
	"github.com/vityaman-edu/gosvm/internal/types"
)

func (bank *Bank) registerPointer(typ *gotypes.Pointer, key types.Key) error {
	elemT := typ.Elem()

	err := bank.Register(elemT)
	if err != nil {
		return err
	}

	bank.nils[key] = bank.allocatePtr("nil", key)

	dom := bank.z3.SortPtr(key)

	// TODO: remove codom function, value is not needed, only sort
	codom, err := bank.z3.Sort(elemT)
	if err != nil {
		return err
	}

	sort := bank.z3.Ctx.ArraySort(dom, codom)
	bank.segments[key] = bank.z3.Ctx.FreshConst("seg_"+string(key), sort).(z3.Array)

	return nil
}

func (bank *Bank) allocatePointer(typ *gotypes.Pointer, key types.Key) (z3.Value, error) {
	ptr := bank.allocatePtr("alloc", key)

	null, err := bank.zeroPointer(typ, key)
	if err != nil {
		return nil, err
	}

	if err := bank.Store(ptr, null); err != nil {
		return nil, err
	}

	return ptr, nil
}

func (bank *Bank) zeroPointer(_ *gotypes.Pointer, key types.Key) (z3.Value, error) {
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
