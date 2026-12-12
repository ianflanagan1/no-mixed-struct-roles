// Package crossing declares values holding structs from other packages of the project, whose classes come from those packages' facts.
package crossing

import (
	"example.com/lib"
	"example.com/shells"
)

// Timer holds lib.Clock, a value only by its unexported parse function, and passes.
type Timer struct {
	C lib.Clock
	P lib.Pair[int, string]
}

// ParseTimer parses a Timer.
func ParseTimer(c lib.Clock) (Timer, error) {
	return Timer{C: c, P: lib.Pair[int, string]{First: 1, Second: ""}}, nil
}

// Route holds a shell and a record from another package.
type Route struct {
	H   shells.Handler       // want `value Route holds a shell marker in field H \(shells.Handler\): `
	Req shells.Request       // want `value Route holds a shell marker in field Req \(shells.Request\): `
	P   lib.Pair[[]int, int] // want `lib.Pair is instantiated with \[\]int, a collection: `
}

func parseRoute(h shells.Handler) (Route, error) {
	var r Route
	r.H = h
	return r, nil
}

// Free holds lib.Clock and has no parse function.
type Free struct { // want `Free is a value by shape but has no parse function: `
	C lib.Clock
}
