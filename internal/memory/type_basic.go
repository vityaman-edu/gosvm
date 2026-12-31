package memory

import (
	"errors"
	"fmt"
	gotypes "go/types"

	"github.com/ebukreev/go-z3/z3"
	"github.com/vityaman-edu/gosvm/internal/types"
)

var ErrUnexpectedSort = errors.New("unexpected sort")

func (bank *Bank) registerBasic(typ *gotypes.Basic, key types.Key) error {
	bank.nils[key] = bank.allocatePtr("nil", key)
	bank.nonNils[key] = make(map[uint64]z3.Value)

	dom := bank.z3.SortPtr(key)

	codom, err := bank.z3.Sort(typ)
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

func (bank *Bank) allocateBasic(typ *gotypes.Basic, key types.Key) (z3.Value, error) {
	ptr := bank.allocatePtr("alloc", key)

	zero, err := bank.zeroBasic(typ)
	if err != nil {
		return nil, err
	}

	err = bank.Store(ptr, zero)
	if err != nil {
		return nil, err
	}

	return ptr, nil
}

func (bank *Bank) zeroBasic(typ *gotypes.Basic) (z3.Value, error) {
	sort, err := bank.z3.Sort(typ)
	if err != nil {
		return nil, err
	}

	switch sort.Kind() {
	case z3.KindBool:
		return bank.z3.Bool(false), nil
	case z3.KindBV:
		return bank.z3.Ctx.FromInt(0, sort), nil
	case z3.KindFloatingPoint:
		return bank.z3.Ctx.FromInt(0, sort), nil
	default:
		return nil, fmt.Errorf("zero: %w %s", ErrUnexpectedSort, sort)
	}
}
