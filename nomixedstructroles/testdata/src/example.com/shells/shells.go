// Package shells declares a shell and a record that other packages of the project import.
package shells

// Handler is a shell.
type Handler struct {
	Next *Handler
}

// Request is a record.
type Request struct {
	Path string `json:"path"`
}
