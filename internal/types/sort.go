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

func (z *Z3) Sort(typ types.Type) (z3.Sort, error) {
	switch typ := typ.(type) {
	case *types.Basic:
		return z.sortBasic(typ)
	case *types.Pointer:
		return z.sortPointer(typ)
	case *types.Struct:
		return z.sortStruct(typ)
	case *types.Named:
		return z.sortNamed(typ)
	default:
		return z3.Sort{}, fmt.Errorf("sort: unsupported go type %s", typ)
	}
}

func (z *Z3) sortBasic(typ *types.Basic) (z3.Sort, error) {
	switch typ.Kind() {
	case types.Float32:
		return z.Ctx.FloatSort(8, 24), nil //nolint:mnd // IEEE 754 binary32.
	case types.Float64:
		return z.Ctx.FloatSort(11, 53), nil //nolint:mnd // IEEE 754 binary64.
	case types.Int:
		return z.Ctx.BVSort(Width(typ)), nil
	case types.Bool:
		return z.Ctx.BoolSort(), nil
	default:
		return z3.Sort{}, fmt.Errorf("sort: unsupported go basic type %s", typ)
	}
}

func (z *Z3) sortPointer(typ *types.Pointer) (z3.Sort, error) {
	elem := typ.Elem()

	key, err := ToKey(elem)
	if err != nil {
		return z3.Sort{}, err
	}

	return z.SortPtr(key), nil
}

func (z *Z3) sortStruct(typ *types.Struct) (z3.Sort, error) {
	key, err := ToKey(typ)
	if err != nil {
		return z3.Sort{}, err
	}

	return z.SortPtr(key), nil
}

func (z *Z3) sortNamed(typ *types.Named) (z3.Sort, error) {
	if typ.TypeArgs().Len() > 0 || typ.TypeParams().Len() > 0 {
		return z3.Sort{}, fmt.Errorf("sort: unsupported named type %s with type args or params", typ.Obj().Id())
	}

	underlying := typ.Underlying()

	if typ.Obj().IsAlias() {
		return z3.Sort{}, fmt.Errorf("sort: unsupported alias named type %s", typ.Obj().Id())
	}

	if _, ok := underlying.(*types.Struct); ok {
		key, err := ToKey(typ)
		if err != nil {
			return z3.Sort{}, err
		}

		return z.SortPtr(key), nil
	}

	return z.Sort(underlying)
}

func (z *Z3) SortPtr(key Key) z3.Sort {
	return z.Ctx.UninterpretedSort(string(key.Ptr()))
}

func KeyPtr(sort z3.Sort) (Key, error) {
	if sort.Kind() != z3.KindUninterpreted {
		return "", fmt.Errorf("ptr key: expected uninterpreted, got %s", sort)
	}

	underlying, err := Key(sort.String()).Elem()
	if err != nil {
		return "", err
	}

	return underlying, nil
}
