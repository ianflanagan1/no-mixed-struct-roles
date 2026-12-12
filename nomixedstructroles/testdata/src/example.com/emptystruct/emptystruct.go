// Package emptystruct declares empty structs beside values, and values holding them, and must pass.
package emptystruct

// idle is an empty struct.
type idle struct{}

// Marker is an empty struct.
type Marker struct{}

// Tagged is a value holding empty structs.
type Tagged struct {
	Name string
	M    Marker
	I    idle
	E    struct{}
}

func parseTagged(name string) (Tagged, error) {
	return Tagged{Name: name, M: Marker{}, I: idle{}, E: struct{}{}}, nil
}
