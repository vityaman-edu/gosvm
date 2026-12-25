package scheduler

import (
	"math"
	"math/rand/v2"
)

type Eisenhower[T any] interface {
	Evaluate(value T) int
}

type DfsEisenhower[T any] struct {
	counter int
}

func NewDfsEisenhower[T any]() *DfsEisenhower[T] {
	return &DfsEisenhower[T]{counter: math.MinInt}
}

func (eisenhower *DfsEisenhower[T]) Evaluate(_ T) int {
	eisenhower.counter++

	return eisenhower.counter
}

type BfsEisenhower[T any] struct {
	counter int
}

func NewBfs[T any]() *BfsEisenhower[T] {
	return &BfsEisenhower[T]{counter: math.MaxInt}
}

func (eisenhower *BfsEisenhower[T]) Evaluate(_ T) int {
	eisenhower.counter--

	return eisenhower.counter
}

type RandomEisenhower[T any] struct {
	rnd *rand.Rand
}

func NewRandom[T any](src rand.Source) *RandomEisenhower[T] {
	return &RandomEisenhower[T]{rnd: rand.New(src)} //nolint:gosec // scheduling
}

func (eisenhower *RandomEisenhower[T]) Evaluate(_ T) int {
	return eisenhower.rnd.IntN(math.MaxInt)
}
