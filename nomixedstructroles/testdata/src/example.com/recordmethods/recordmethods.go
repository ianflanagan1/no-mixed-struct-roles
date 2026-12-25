// Package recordmethods declares records with methods, and records and
// shells that pass.
package recordmethods

import "net/http"

// Sender is a driven adapter disguised as a record by its tags.
type Sender struct {
	DryRun bool         `cfg:"dry_run"`
	Client *http.Client `cfg:"client"`
}

// Send is a pointer-receiver method of a record.
func (s *Sender) Send(r *http.Request) (*http.Response, error) { // want `record Sender declares method Send: a record holds only plain data that an adapter reads or writes at a boundary; move the method to a shell that holds the record, or, if Sender is a shell, remove its field tags`
	return s.Client.Do(r)
}

// Row is a record with a value-receiver method.
type Row struct {
	ID   int    `db:"id"`
	Name string `db:"name"`
}

// Label is a value-receiver method of a record.
func (r Row) Label() string { // want `record Row declares method Label: `
	return r.Name
}

// Pair is a generic record with a method.
type Pair[A, B any] struct {
	First  A `json:"first"`
	Second B `json:"second"`
}

// Swap is a method of a generic record.
func (p Pair[A, B]) Swap() Pair[B, A] { // want `record Pair declares method Swap: `
	return Pair[B, A]{First: p.Second, Second: p.First}
}

// Body is a record with no methods, which passes.
type Body struct {
	Urgent bool `json:"urgent"`
}

// Client is a shell that holds a record, which passes.
type Client struct {
	Body Body
	HTTP *http.Client
}

// Do is a method of a shell.
func (c *Client) Do(r *http.Request) (*http.Response, error) {
	return c.HTTP.Do(r)
}

// Embedder is a record that embeds another record; Body has no methods to
// promote, and Embedder declares none, so it passes.
type Embedder struct {
	Body  `json:"body"`
	Extra string `json:"extra"`
}
