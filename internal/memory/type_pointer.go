package memory

import (
	"fmt"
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
	bank.nonNils[key] = make(map[uint64]z3.Value)

	dom := bank.z3.SortPtr(key)

	codom, err := bank.z3.Sort(elemT)
	if err != nil {
		return err
	}

	sort := bank.z3.Ctx.ArraySort(dom, codom)

	seg, err := bank.freshArray("seg_"+string(key), sort)
	if err != nil {
		return err
	}

	bank.segments[key] = seg
	bank.entrySegments[key] = seg

	return nil
}

func (bank *Bank) allocatePointer(typ *gotypes.Pointer, key types.Key) (z3.Value, error) {
	ptr := bank.allocatePtr("alloc", key)

	null, err := bank.zeroPointer(typ, key)
	if err != nil {
		return nil, err
	}

	err = bank.Store(ptr, null)
	if err != nil {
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

func (bank *Bank) freshArray(name string, sort z3.Sort) (z3.Array, error) {
	value := bank.z3.Ctx.FreshConst(name, sort)

	arr, ok := value.(z3.Array)
	if !ok {
		return z3.Array{}, fmt.Errorf("fresh: %w %s, expected array", ErrUnexpectedSort, sort)
	}

	return arr, nil
}
