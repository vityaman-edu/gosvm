package memory

import (
	"errors"
	"fmt"
	"go/types"

	"github.com/ebukreev/go-z3/z3"
	"github.com/vityaman-edu/gosvm/internal/smt"
	"golang.org/x/tools/go/types/typeutil"
)

type addrSort string

var errUnsupportedGoType = errors.New("unsupported go type")

type addrSorts struct {
	z3           *smt.Z3
	sortByName   map[addrSort]z3.Sort
	nameByGoType typeutil.Map
}

func newAddrSorts(solver *smt.Z3) *addrSorts {
	return &addrSorts{
		z3:           solver,
		sortByName:   make(map[addrSort]z3.Sort),
		nameByGoType: typeutil.Map{},
	}
}

func (registry *addrSorts) getAddrSortFromType(typ types.Type) (z3.Sort, error) {
	if name, ok := registry.nameByGoType.At(typ).(addrSort); ok {
		return registry.sortByName[name], nil
	}

	name, err := registry.makeAddrSortFromType(typ)
	if err != nil {
		return z3.Sort{}, err
	}

	sort := registry.z3.Ctx.UninterpretedSort(name)
	registry.sortByName[addrSort(name)] = sort

	return sort, nil
}

func (registry *addrSorts) makeAddrSortFromType(typ types.Type) (string, error) {
	switch typ := types.Unalias(typ).(type) {
	case *types.Basic:
		return registry.makeAddrSortFromBasicType(typ)
	default:
		return "", fmt.Errorf("%w %s", errUnsupportedGoType, typ)
	}
}

func (registry *addrSorts) makeAddrSortFromBasicType(typ *types.Basic) (string, error) {
	return "Addr_" + typ.Name(), nil
}

func toAddrSort(sort z3.Sort) addrSort {
	return addrSort(sort.String())
}
