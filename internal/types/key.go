package types

import (
	"fmt"
	"go/types"
	"strings"
)

type Key string

func (key Key) Ptr() Key {
	return "ptr_" + key
}

func (key Key) IsPtr() bool {
	return strings.HasPrefix(string(key), "ptr_")
}

func (key Key) Elem() (Key, error) {
	if !key.IsPtr() {
		return "", fmt.Errorf("elem: expected ptr, got %s", key)
	}

	return Key(strings.TrimPrefix(string(key), "ptr_")), nil
}

func ToKey(typ types.Type) (Key, error) {
	switch typ := typ.(type) {
	case *types.Basic:
		return toKeyBasic(typ)
	case *types.Pointer:
		return toKeyPointer(typ)
	case *types.Struct:
		return toKeyStruct(typ)
	case *types.Named:
		return toKeyNamed(typ)
	default:
		return "", fmt.Errorf("key: unsupported go type %s", typ)
	}
}

func toKeyBasic(typ *types.Basic) (Key, error) {
	// TODO: byte and uint8
	return Key(typ.Name()), nil
}

func toKeyPointer(typ *types.Pointer) (Key, error) {
	elem, err := ToKey(typ.Elem())
	if err != nil {
		return "", err
	}

	return elem.Ptr(), nil
}

func toKeyStruct(typ *types.Struct) (Key, error) {
	var key strings.Builder

	key.WriteString("struct")
	for i := 0; i < typ.NumFields(); i++ {
		field, err := ToKey(typ.Field(i).Type())
		if err != nil {
			return "", err
		}

		key.WriteString("_")
		key.WriteString(typ.Field(i).Name())
		key.WriteString("_")
		key.WriteString(string(field))
	}

	return Key(key.String()), nil
}

func toKeyNamed(typ *types.Named) (Key, error) {
	if typ.TypeArgs().Len() > 0 || typ.TypeParams().Len() > 0 {
		return "", fmt.Errorf("key: unsupported named type %s with type args or params", typ.Obj().Id())
	}

	if typ.Obj().IsAlias() {
		return "", fmt.Errorf("key: unsupported alias named type %s", typ.Obj().Id())
	}

	return Key(typ.Obj().Id()), nil
}
