package conma

import (
	"github.com/ezraisw/conma/condition"
	"github.com/ezraisw/conma/mapping"
)

type Entry[T, R any] struct {
	// The condition to satisfy.
	Cond condition.Condition[T]

	// The mapper which will produce the value.
	Mapper mapping.MapperFunc[T, R]
}

// A conditional map from elements of type T to results of type R.
type Map[T, R any] struct {
	entries []Entry[T, R]
}

// Create a new empty conditional map.
func New[T, R any]() *Map[T, R] {
	return &Map[T, R]{
		entries: make([]Entry[T, R], 0),
	}
}

// Create a conditional map with a copy of the given entries.
func NewWithEntries[T, R any](entries []Entry[T, R]) *Map[T, R] {
	return &Map[T, R]{
		entries: append([]Entry[T, R](nil), entries...),
	}
}

// Set a new entry for the map.
func (m *Map[T, R]) Set(cond condition.Condition[T], mapper mapping.MapperFunc[T, R]) {
	m.entries = append(m.entries, Entry[T, R]{
		Cond:   cond,
		Mapper: mapper,
	})
}

// Map a slice from the list of entries.
//
// Mapping a slice is a O(mn) operation where
// m is the number of entries and n the number of elements in the slice.
//
// It is always faster to use Go map when only equality is used.
func (m Map[T, R]) MapSlice(values []T) []R {
	mapped := make([]R, 0)
	for i := range values {
		for _, entry := range m.entries {
			mctx := condition.MatchContext[T]{
				Values:       values,
				CurrentIndex: i,
			}

			if entry.Cond.Test(mctx) {
				mapped = append(mapped, entry.Mapper(mctx.CurrentValue()))
			}
		}
	}

	return mapped
}
