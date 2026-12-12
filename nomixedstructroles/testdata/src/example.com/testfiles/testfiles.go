// Package testfiles declares a value whose only parse function is in a test file.
package testfiles

// Point is a value by shape.
type Point struct { // want `Point is a value by shape but has no parse function: `
	X int
}
