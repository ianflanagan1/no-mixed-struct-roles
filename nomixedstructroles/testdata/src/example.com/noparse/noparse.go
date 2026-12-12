// Package noparse declares structs that are values by shape, some without a parse function.
package noparse

import "errors"

// Point is a value by shape with no parse function.
type Point struct { // want `Point is a value by shape but has no parse function: give it a parse function, Parse… or parse…, returning \(Point, error\)`
	X int
	Y int
}

// Pair is a generic value by shape with no parse function.
type Pair[A, B any] struct { // want `Pair is a value by shape but has no parse function: give it a parse function, Parse… or parse…, returning \(Pair\[A, B\], error\)`
	First  A
	Second B
}

// Wrong has functions that are not parse functions: a method, a wrong name
// and wrong results.
type Wrong struct { // want `Wrong is a value by shape but has no parse function: `
	N int
}

// Parse is a method, not a parse function.
func (w Wrong) Parse() (Wrong, error) { return w, nil }

// Parser has a lower-case letter after Parse.
func Parser(n int) (Wrong, error) { return Wrong{N: n}, nil }

// ParseWrong returns a bool, not an error.
func ParseWrong(n int) (Wrong, bool) { return Wrong{N: n}, true }

// Line has a parse function and passes.
type Line struct {
	From Point
	To   Point
}

func parseLine(from, to Point) (Line, error) {
	if from == to {
		return Line{}, errors.New("empty line")
	}
	return Line{From: from, To: to}, nil
}

// Opt is generic and has a generic parse function, and passes.
type Opt[T any] struct {
	V T
}

// ParseOpt parses an Opt.
func ParseOpt[T any](v T) (Opt[T], error) {
	return Opt[T]{V: v}, nil
}
