// Package mixedpackage declares values beside a shell and a record.
package mixedpackage

// Port is a value.
type Port struct { // want `package mixedpackage declares value Port beside shell Server: move the value to a package of values, apart from shells and records`
	N int
}

func parsePort(n int) (Port, error) {
	return Port{N: n}, nil
}

// Server is a shell.
type Server struct {
	Port  Port
	Count *int
}

// Request is a record.
type Request struct {
	Path string `json:"path"`
}

// Host is another value.
type Host struct { // want `package mixedpackage declares value Host beside shell Server: `
	Name string
}

func parseHost(name string) (Host, error) {
	return Host{Name: name}, nil
}

// idle is an empty struct, which counts as none of them.
type idle struct{}
