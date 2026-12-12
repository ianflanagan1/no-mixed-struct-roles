// Package localvalue declares a value by shape inside a function, where no parse function can return it.
package localvalue

// Sum adds pairs.
func Sum(a, b int) int {
	type pair struct { // want `pair is a value by shape declared inside a function, where no parse function can return it: declare it at package level and give it a parse function, Parse… or parse…, returning \(pair, error\)`
		A int
		B int
	}
	p := pair{A: a, B: b}
	return p.A + p.B
}
