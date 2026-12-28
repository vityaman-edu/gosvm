package memory

import (
	"fmt"
	"go/types"

	"github.com/ebukreev/go-z3/z3"
	"github.com/vityaman-edu/gosvm/internal/smt"
	"golang.org/x/tools/go/types/typeutil"
)

type addrSort string

type addrSorts struct {
	z3           *smt.Z3
	nameByGoType typeutil.Map
	sortByName   map[addrSort]z3.Sort
}

func newAddrSorts(solver *smt.Z3) *addrSorts {
	return &addrSorts{
		z3:           solver,
		nameByGoType: typeutil.Map{},
		sortByName:   make(map[addrSort]z3.Sort),
	}
}

func (registry *addrSorts) getAddrSortFromType(t types.Type) (z3.Sort, error) {
	name := registry.nameByGoType.At(t)
	if name != nil {
		return registry.sortByName[addrSort(name.(string))], nil
	}

	name, err := registry.makeAddrSortFromType(t)
	if err != nil {
		return z3.Sort{}, err
	}

	sort := registry.z3.Ctx.UninterpretedSort(name.(string))
	registry.sortByName[addrSort(name.(string))] = sort

	return sort, nil
}

func (registry *addrSorts) makeAddrSortFromType(t types.Type) (string, error) {
	switch t := types.Unalias(t).(type) {
	case *types.Basic:
		return registry.makeAddrSortFromBasicType(t)
	default:
		return "", fmt.Errorf("unsupported go type %s", t)
	}
}

func (registry *addrSorts) makeAddrSortFromBasicType(t *types.Basic) (string, error) {
	return "Addr_" + t.Name(), nil
}

func toAddrSort(sort z3.Sort) addrSort {
	return addrSort(sort.String())
}
