// Package crossingrecord declares records holding structs from other packages of the project.
package crossingrecord

import (
	"example.com/lib"
	"example.com/shells"
)

// Event is a record.
type Event struct {
	Clock   lib.Clock       `json:"clock"`   // want `record Event has field Clock holding lib.Clock, a project value type: `
	Handler *shells.Handler `json:"handler"` // want `record Event has field Handler holding shells.Handler, a project shell struct: `
	Req     shells.Request  `json:"req"`
}
