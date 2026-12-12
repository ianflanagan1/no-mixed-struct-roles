// Package unexportedfield declares values with unexported and blank fields.
package unexportedfield

import "errors"

// Money has an unexported field.
type Money struct {
	Currency string
	pence    int // want `value Money has unexported field pence: export it; every field of a value is exported`
}

func parseMoney(currency string, pence int) (Money, error) {
	if currency == "" {
		return Money{}, errors.New("no currency")
	}
	return Money{Currency: currency, pence: pence}, nil
}

// Padded has a blank field.
type Padded struct {
	N int
	_ int // want `value Padded has blank field _: remove it; every field of a value is exported`
}

// ParsePadded parses a Padded.
func ParsePadded(n int) (Padded, error) {
	return Padded{N: n}, nil
}

// Nested has an anonymous struct field whose own field is unexported.
type Nested struct {
	Inner struct {
		A int
		b int // want `value Nested has unexported field b: export it; every field of a value is exported`
	}
}

// ParseNested parses a Nested.
func ParseNested(a int) (Nested, error) {
	var n Nested
	n.Inner.A = a
	return n, nil
}

// Exported has only exported fields, and passes.
type Exported struct {
	A int
	B string
}

// ParseExported parses an Exported.
func ParseExported(a int, b string) (Exported, error) {
	return Exported{A: a, B: b}, nil
}
