// Package thirdparty declares types in another module, which records may hold and values may not.
package thirdparty

// Port is a named int.
type Port int

// Server is a struct.
type Server struct{ Port Port }
