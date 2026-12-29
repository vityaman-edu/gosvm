package types

import (
	"fmt"
	"go/types"

	"github.com/ebukreev/go-z3/z3"
	"github.com/vityaman-edu/gosvm/internal/smt"
)

type Z3 struct {
	*smt.Z3
}

func (z Z3) PtrSort(key TypeKey) z3.Sort {
	return z.Ctx.UninterpretedSort(string(key.ToPtr()))
}

func (z Z3) Sort(typ types.Type) (z3.Sort, error) {
	switch typ := typ.(type) {
	case *types.Basic:
		return z.sortBasic(typ)
	case *types.Pointer:
		return z.sortPointer(typ)
	default:
		return z3.Sort{}, fmt.Errorf("%w: %s", ErrTypeNotSupported, typ)
	}
}

func (z Z3) sortBasic(basic *types.Basic) (z3.Sort, error) {
	switch basic.Kind() {
	case types.Float32:
		return z.Ctx.FloatSort(8, 24), nil //nolint:mnd // IEEE 754 binary32.
	case types.Float64:
		return z.Ctx.FloatSort(11, 53), nil //nolint:mnd // IEEE 754 binary64.
	case types.Int:
		return z.Ctx.BVSort(Width(basic)), nil
	case types.Bool:
		return z.Ctx.BoolSort(), nil
	default:
		return z3.Sort{}, fmt.Errorf("%w: %s", ErrTypeNotSupported, basic)
	}
}

func (z Z3) sortPointer(pointer *types.Pointer) (z3.Sort, error) {
	key, err := ToTypeKey(pointer.Elem())
	if err != nil {
		return z3.Sort{}, err
	}

	return z.Ctx.UninterpretedSort(string(key.ToPtr())), nil
}
