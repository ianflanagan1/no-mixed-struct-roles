// Package instantiation instantiates generic values with type arguments that are and aren't value-safe.
package instantiation

import (
	"time"

	"example.com/lib"
)

// Pair is a generic value.
type Pair[A, B any] struct {
	First  A
	Second B
}

func parsePair[A, B any](a A, b B) (Pair[A, B], error) {
	return Pair[A, B]{First: a, Second: b}, nil
}

// Port is a named int.
type Port int

// Uses holds instantiations.
type Uses struct {
	Good   Pair[int, Port]
	Nested Pair[Pair[int, string], [2]Port]
	Bad    Pair[[]int, int]         // want `Pair is instantiated with \[\]int, a collection: instantiate a value only with types a value may hold: basic types, project values, empty structs and sealed sum types`
	Ptr    Pair[int, *int]          // want `Pair is instantiated with \*int, a shell marker: `
	Time   lib.Pair[time.Time, int] // want `lib.Pair is instantiated with time.Time, a shell marker: `
}

func parseUses(good Pair[int, Port]) (Uses, error) {
	_, err := parsePair[map[string]int](map[string]int{}, 1) // want `Pair is instantiated with map\[string\]int, a collection: `
	if err != nil {
		return Uses{}, err
	}
	_, err = parsePair([]string{}, 1) // want `Pair is instantiated with \[\]string, a collection: `
	if err != nil {
		return Uses{}, err
	}
	var u Uses
	u.Good = good
	return u, nil
}
