package types

import (
	"go/types"
	"strconv"
)

func Sign(t types.Type) int {
	basic, ok := t.Underlying().(*types.Basic)
	if !ok {
		return 0
	}

	i := basic.Info()
	switch {
	case i&types.IsUnsigned != 0:
		return +1
	case i&types.IsInteger != 0:
		return -1
	default:
		return 0
	}
}

func Width(t types.Type) int {
	basic, ok := t.Underlying().(*types.Basic)
	if !ok {
		return 0
	}

	switch basic.Kind() {
	case types.Int8, types.Uint8:
		return 8 //nolint:mnd // no way
	case types.Int16, types.Uint16:
		return 16 //nolint:mnd // no way
	case types.Int32, types.Uint32:
		return 32 //nolint:mnd // no way
	case types.Int64, types.Uint64:
		return 64 //nolint:mnd // no way
	case types.Int, types.Uint, types.Uintptr:
		return strconv.IntSize
	default:
		return 0
	}
}
