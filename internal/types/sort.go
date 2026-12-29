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

func (z Z3) Sort(t types.Type) (z3.Sort, error) {
	switch t := t.(type) {
	case *types.Basic:
		return z.sortBasic(t)
	case *types.Pointer:
		return z.sortPointer(t)
	case *types.Struct:
		return z3.Sort{}, fmt.Errorf("type struct %s not supported", t)
	case *types.Slice:
		return z3.Sort{}, fmt.Errorf("type slice %s not supported", t)
	case *types.Array:
		return z3.Sort{}, fmt.Errorf("type array %s not supported", t)
	case *types.Map:
		return z3.Sort{}, fmt.Errorf("type map %s not supported", t)
	case *types.Chan:
		return z3.Sort{}, fmt.Errorf("type chan %s not supported", t)
	case *types.Signature:
		return z3.Sort{}, fmt.Errorf("type signature %s not supported", t)
	case *types.Interface:
		return z3.Sort{}, fmt.Errorf("type interface %s not supported", t)
	case *types.Named:
		return z3.Sort{}, fmt.Errorf("type named %s not supported", t)
	case *types.Alias:
		return z3.Sort{}, fmt.Errorf("type alias %s not supported", t)
	case *types.TypeParam:
		return z3.Sort{}, fmt.Errorf("type type param %s not supported", t)
	case *types.Tuple:
		return z3.Sort{}, fmt.Errorf("type tuple %s not supported", t)
	case *types.Union:
		return z3.Sort{}, fmt.Errorf("type union %s not supported", t)
	default:
		panic("unexpected go type")
	}
}

func (z Z3) sortBasic(t *types.Basic) (z3.Sort, error) {
	switch t.Kind() {
	case types.Float32:
		return z.Ctx.FloatSort(8, 24), nil //nolint:mnd // IEEE 754 binary32.
	case types.Float64:
		return z.Ctx.FloatSort(11, 53), nil //nolint:mnd // IEEE 754 binary64.
	case types.Int:
		return z.Ctx.BVSort(Width(t)), nil
	case types.Bool:
		return z.Ctx.BoolSort(), nil
	default:
		return z3.Sort{}, fmt.Errorf("type %s is not supported", t)
	}
}

func (z Z3) sortPointer(t *types.Pointer) (z3.Sort, error) {
	key, err := ToTypeKey(t.Elem())
	if err != nil {
		return z3.Sort{}, nil
	}

	return z.Ctx.UninterpretedSort(string(key.ToPtr())), nil
}
