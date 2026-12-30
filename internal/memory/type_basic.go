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

	dom := bank.z3.SortPtr(key)

	undefined, err := bank.undefinedBasic(typ, key)
	if err != nil {
		return err
	}

	sort := bank.z3.Ctx.ArraySort(dom, undefined.Sort())
	bank.segments[key] = bank.z3.Ctx.FreshConst("seg_"+string(key), sort).(z3.Array)

	return nil
}

func (bank *Bank) allocateBasic(typ *gotypes.Basic, key types.Key) (z3.Value, error) {
	ptr := bank.allocatePtr("alloc", key)

	zero, err := bank.zeroBasic(typ)
	if err != nil {
		return nil, err
	}

	if err := bank.Store(ptr, zero); err != nil {
		return nil, err
	}

	return ptr, nil
}

func (bank *Bank) undefinedBasic(typ *gotypes.Basic, _ types.Key) (z3.Value, error) {
	return bank.zeroBasic(typ)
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
