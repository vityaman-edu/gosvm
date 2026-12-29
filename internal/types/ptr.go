package types

import (
	"fmt"
	"go/types"
	"strings"

	"github.com/ebukreev/go-z3/z3"
)

const addrPrefix = "ptr_"

type TypeKey string

func (key TypeKey) ToPtr() TypeKey {
	return addrPrefix + key
}

func GetElemTypeKey(v z3.Value) (TypeKey, error) {
	s := v.Sort()

	if s.Kind() != z3.KindUninterpreted {
		return "", fmt.Errorf("sort %s is not uninterpreted", s)
	}

	name := s.String()
	if !strings.HasPrefix(name, addrPrefix) {
		return "", fmt.Errorf("sort %s is not ptr", s)
	}

	name = strings.TrimPrefix(name, addrPrefix)

	return TypeKey(name), nil
}

func ToTypeKey(t types.Type) (TypeKey, error) {
	switch t := t.(type) {
	case *types.Basic:
		return TypeKey(t.Name()), nil

	case *types.Pointer:
		name, err := ToTypeKey(t.Elem())
		if err != nil {
			return "", err
		}

		return name.ToPtr(), nil

	case *types.Struct:
		return "", fmt.Errorf("type struct %s not supported", t)

	case *types.Slice:
		return "", fmt.Errorf("type slice %s not supported", t)

	case *types.Array:
		return "", fmt.Errorf("type array %s not supported", t)

	case *types.Map:
		return "", fmt.Errorf("type map %s not supported", t)

	case *types.Chan:
		return "", fmt.Errorf("type chan %s not supported", t)

	case *types.Signature:
		return "", fmt.Errorf("type signature %s not supported", t)

	case *types.Interface:
		return "", fmt.Errorf("type interface %s not supported", t)

	case *types.Named:
		return "", fmt.Errorf("type named %s not supported", t)

	case *types.Alias:
		return "", fmt.Errorf("type alias %s not supported", t)

	case *types.TypeParam:
		return "", fmt.Errorf("type type param %s not supported", t)

	case *types.Tuple:
		return "", fmt.Errorf("type tuple %s not supported", t)

	case *types.Union:
		return "", fmt.Errorf("type union %s not supported", t)

	default:
		panic("unexpected go type")
	}
}
