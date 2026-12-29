package memory

import (
	gotypes "go/types"

	"github.com/ebukreev/go-z3/z3"
	"github.com/vityaman-edu/gosvm/internal/types"
)

type TypeKey = types.TypeKey

type TZ3 = types.Z3

func GetElemTypeKey(v z3.Value) (TypeKey, error) {
	return types.GetElemTypeKey(v)
}

func ToTypeKey(t gotypes.Type) (TypeKey, error) {
	return types.ToTypeKey(t)
}
