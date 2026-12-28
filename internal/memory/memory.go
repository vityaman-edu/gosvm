package memory

import (
	"go/types"
	"maps"

	"github.com/ebukreev/go-z3/z3"
	"github.com/vityaman-edu/gosvm/internal/smt"
)

type Memory struct {
	z3             *smt.Z3
	addrSorts      *addrSorts
	distinctBySort map[addrSort][]z3.Value
	areaBySort     map[addrSort]z3.Array
}

func New(solver *smt.Z3) *Memory {
	return &Memory{
		z3:             solver,
		addrSorts:      newAddrSorts(solver),
		distinctBySort: make(map[addrSort][]z3.Value),
		areaBySort:     make(map[addrSort]z3.Array),
	}
}

func (memory *Memory) Clone() *Memory {
	return &Memory{
		z3:             memory.z3,
		addrSorts:      memory.addrSorts,
		distinctBySort: maps.Clone(memory.distinctBySort),
		areaBySort:     maps.Clone(memory.areaBySort),
	}
}

func (memory *Memory) Condition() z3.Bool {
	cond := memory.z3.Bool(true)
	for _, addr := range memory.distinctBySort {
		cond.And(memory.z3.Ctx.Distinct(addr...))
	}
	return cond
}

func (memory *Memory) Allocate(t types.Type) (z3.Value, error) {
	sort, err := memory.addrSorts.getAddrSortFromType(t)
	if err != nil {
		return nil, err
	}

	name := toAddrSort(sort)
	addr := memory.z3.Ctx.FreshConst("alloc", sort)

	memory.distinctBySort[name] = append(memory.distinctBySort[name], addr)

	return addr, nil
}

func (memory *Memory) Load(addr z3.Value) z3.Value {
	area := memory.getAreaBySort(addr.Sort(), z3.Sort{})
	return area.Select(addr)
}

func (memory *Memory) Store(addr z3.Value, val z3.Value) {
	area := memory.getAreaBySort(addr.Sort(), val.Sort())
	memory.areaBySort[toAddrSort(addr.Sort())] = area.Store(addr, val)
}

func (memory *Memory) getAreaBySort(addrSort z3.Sort, valSort z3.Sort) z3.Array {
	addrSortName := toAddrSort(addrSort)

	area, ok := memory.areaBySort[addrSortName]
	if ok {
		return area
	}

	return memory.z3.Ctx.ConstArray(addrSort, memory.defval(valSort))
}

func (memory *Memory) defval(sort z3.Sort) z3.Value {
	return memory.z3.Ctx.FreshConst("def", sort)
}
