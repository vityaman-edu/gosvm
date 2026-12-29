package types

import (
	"errors"
	"fmt"
	"go/types"
	"strings"

	"github.com/ebukreev/go-z3/z3"
)

const addrPrefix = "ptr_"

var (
	ErrSortNotUninterpreted = errors.New("sort is not uninterpreted")
	ErrSortNotPointer       = errors.New("sort is not ptr")
	ErrTypeNotSupported     = errors.New("type is not supported")
)

type TypeKey string

func (key TypeKey) ToPtr() TypeKey {
	return addrPrefix + key
}

func GetElemTypeKey(v z3.Value) (TypeKey, error) {
	sort := v.Sort()

	if sort.Kind() != z3.KindUninterpreted {
		return "", fmt.Errorf("%w: %s", ErrSortNotUninterpreted, sort)
	}

	name := sort.String()
	if !strings.HasPrefix(name, addrPrefix) {
		return "", fmt.Errorf("%w: %s", ErrSortNotPointer, sort)
	}

	name = strings.TrimPrefix(name, addrPrefix)

	return TypeKey(name), nil
}

func ToTypeKey(typ types.Type) (TypeKey, error) {
	switch typ := typ.(type) {
	case *types.Basic:
		return TypeKey(typ.Name()), nil

	case *types.Pointer:
		key, err := ToTypeKey(typ.Elem())
		if err != nil {
			return "", err
		}

		return key.ToPtr(), nil

	default:
		return "", fmt.Errorf("%w: %s", ErrTypeNotSupported, typ)
	}
}
