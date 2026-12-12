// Package lib declares values that other packages of the project import.
package lib

import "errors"

// Clock holds only value-safe fields and has a method with a pointer
// receiver, but its unexported parse function, which export data leaves
// out, makes it a value.
type Clock struct {
	Tick int
}

func parseClock(tick int) (Clock, error) {
	if tick < 0 {
		return Clock{}, errors.New("negative tick")
	}
	return Clock{Tick: tick}, nil
}

// Advance is a pointer method, which no-value-mutation reports.
func (c *Clock) Advance() { c.Tick++ }

// Pair is a generic value.
type Pair[A, B any] struct {
	First  A
	Second B
}

// ParsePair parses a Pair.
func ParsePair[A, B any](a A, b B) (Pair[A, B], error) {
	return Pair[A, B]{First: a, Second: b}, nil
}
