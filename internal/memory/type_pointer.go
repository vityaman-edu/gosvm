package memory

import (
	"fmt"
	gotypes "go/types"

	"github.com/ebukreev/go-z3/z3"
	"github.com/vityaman-edu/gosvm/internal/types"
)

func (bank *Bank) registerPointer(typ *gotypes.Pointer, key types.Key) error {
	err := bank.Register(typ.Elem())
	if err != nil {
		return err
	}

	dom := bank.z3.SortPtr(key)

	codom, err := bank.z3.Sort(typ)
	if err != nil {
		return err
	}

	bank.isLazy[key] = bank.z3.Ctx.ConstArray(dom, bank.z3.Bool(true))
	bank.isExternal[key] = bank.z3.Ctx.FuncDecl("isExternal_"+string(key), []z3.Sort{dom}, bank.z3.Ctx.BoolSort())

	null, err := bank.allocateExternalPtr(key)
	if err != nil {
		return err
	}

	bank.nils[key] = null
	bank.nonNils[key] = make(map[uint64]z3.Value)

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
	ptr, err := bank.allocateInternalPtr(key)
	if err != nil {
		return nil, err
	}

	null, err := bank.zeroPointer(typ, key)
	if err != nil {
		return nil, err
	}

	err = bank.storeZero(ptr, null)
	if err != nil {
		return nil, err
	}

	return ptr, nil
}

func (bank *Bank) allocateLazyPointer(typ *gotypes.Pointer, key types.Key) (z3.Value, error) {
	ptr := bank.allocatePtr("lazy", key)

	err := bank.deriveExternal(typ, ptr, key)
	if err != nil {
		return nil, err
	}

	return ptr, nil
}

func (bank *Bank) deriveExternalPointer(_ *gotypes.Pointer, ptr z3.Value, key types.Key) error {
	return bank.AssumeExternal(bank.segments[key].Select(ptr))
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

	bank.isLazy[key] = bank.isLazy[key].Store(ptr, bank.z3.Bool(false))

	return ptr
}

func (bank *Bank) allocateInternalPtr(key types.Key) (z3.Value, error) {
	ptr := bank.allocatePtr("alloc", key)

	err := bank.assumeExternal(ptr, false)
	if err != nil {
		return nil, err
	}

	return ptr, nil
}

func (bank *Bank) allocateExternalPtr(key types.Key) (z3.Value, error) {
	ptr := bank.allocatePtr("nil", key)

	err := bank.assumeExternal(ptr, true)
	if err != nil {
		return nil, err
	}

	return ptr, nil
}

func (bank *Bank) storeZero(ptr, val z3.Value) error {
	key, err := types.PtrKey(ptr)
	if err != nil {
		return err
	}

	arr, found := bank.segments[key]
	if !found {
		return fmt.Errorf("store: %w %s", ErrNoSegmentFor, key)
	}

	bank.segments[key] = arr.Store(ptr, val)

	return nil
}

func (bank *Bank) freshArray(name string, sort z3.Sort) (z3.Array, error) {
	value := bank.z3.Ctx.FreshConst(name, sort)

	arr, ok := value.(z3.Array)
	if !ok {
		return z3.Array{}, fmt.Errorf("fresh: %w %s, expected array", ErrUnexpectedSort, sort)
	}

	return arr, nil
}
