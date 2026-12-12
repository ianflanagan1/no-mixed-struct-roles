// Package shellsandrecords declares shells beside records, and must pass.
package shellsandrecords

// Request is a record.
type Request struct {
	Path string `json:"path"`
}

// Handler is a shell that reads Requests.
type Handler struct {
	Next *Handler
	Last Request
}

// idle is an empty struct.
type idle struct{}
