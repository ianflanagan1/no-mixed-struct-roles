package testfiles

import "testing"

// parsePoint is in a test file, so it isn't Point's parse function.
func parsePoint(x int) (Point, error) {
	return Point{X: x}, nil
}

// fixture is a value by shape in a test file.
type fixture struct { // want `fixture is a value by shape but has no parse function: `
	Name string
}

func TestSomething(t *testing.T) {
	_, _ = parsePoint(1)
	_ = fixture{Name: ""}
}
