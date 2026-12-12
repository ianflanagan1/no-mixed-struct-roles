// Package shellallowed declares shells, which may hold anything, and must pass.
package shellallowed

import (
	"sync"
	"time"
)

// Store is a port.
type Store interface {
	Load(key string) (string, error)
}

// Port is a value type, which a shell may hold.
type Port int

// Cache holds a map and a port.
type Cache struct {
	Entries map[string]string
	Store   Store
	Port    Port
	hits    int
	_       int
}

// Counter holds only value-safe fields but has a method with a pointer
// receiver, so it is a shell.
type Counter struct {
	N int
}

// Add adds one.
func (c *Counter) Add() { c.N++ }

// Clock holds a standard-library type.
type Clock struct {
	Now time.Time
	Mu  sync.Mutex
}

// Box is a generic shell, which any type argument may instantiate.
type Box[T any] struct {
	Items []T
}

// Fill fills a box.
func Fill(b Box[*int]) Box[func()] {
	_ = b
	return Box[func()]{Items: nil}
}

// Run declares a shell inside a function.
func Run() int {
	type state struct {
		Seen map[string]bool
	}
	s := state{Seen: map[string]bool{}}
	return len(s.Seen)
}
