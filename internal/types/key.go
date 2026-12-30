package types

import (
	"errors"
	"fmt"
	"go/types"
	"strings"
)

type Key string

var (
	ErrExpectedPtr       = errors.New("expected ptr")
	ErrUnsupportedGoType = errors.New("unsupported go type")
	ErrUnsupportedNamed  = errors.New("unsupported named type with type args or params")
	ErrUnsupportedAlias  = errors.New("unsupported alias named type")
)

func (key Key) Ptr() Key {
	return "ptr_" + key
}

func (key Key) IsPtr() bool {
	return strings.HasPrefix(string(key), "ptr_")
}

func (key Key) Elem() (Key, error) {
	if !key.IsPtr() {
		return "", fmt.Errorf("elem: %w, got %s", ErrExpectedPtr, key)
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
		return "", fmt.Errorf("key: %w %s", ErrUnsupportedGoType, typ)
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

	for field := range typ.Fields() {
		fieldKey, err := ToKey(field.Type())
		if err != nil {
			return "", err
		}

		key.WriteString("_")
		key.WriteString(field.Name())
		key.WriteString("_")
		key.WriteString(string(fieldKey))
	}

	return Key(key.String()), nil
}

func toKeyNamed(typ *types.Named) (Key, error) {
	if typ.TypeArgs().Len() > 0 || typ.TypeParams().Len() > 0 {
		return "", fmt.Errorf("key: %w %s", ErrUnsupportedNamed, typ.Obj().Id())
	}

	if typ.Obj().IsAlias() {
		return "", fmt.Errorf("key: %w %s", ErrUnsupportedAlias, typ.Obj().Id())
	}

	return Key(typ.Obj().Id()), nil
}
