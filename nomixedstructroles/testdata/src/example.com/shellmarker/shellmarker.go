// Package shellmarker declares a value, pinned by its parse function, that holds shell markers.
package shellmarker

import (
	"time"

	"other.org/thirdparty"
)

// Port is a project named type over a pointer.
type Port *int

// Sealed is a sum type, which a value may hold.
type Sealed interface{ isSealed() }

// Open is an interface anyone can implement.
type Open interface{ Do() }

// Job holds every kind of shell marker.
type Job struct {
	Next    *Job              // want `value Job holds a shell marker in field Next \(\*Job\): a value holds only basic types, project values, empty structs and sealed sum types; move the field to a shell`
	Err     error             // want `value Job holds a shell marker in field Err \(error\): `
	At      time.Time         // want `value Job holds a shell marker in field At \(time.Time\): `
	Run     func()            // want `value Job holds a shell marker in field Run \(func\(\)\): `
	Done    chan int          // want `value Job holds a shell marker in field Done \(chan int\): `
	Any     any               // want `value Job holds a shell marker in field Any \(any\): `
	Do      Open              // want `value Job holds a shell marker in field Do \(Open\): `
	Ref     Port              // want `value Job holds a shell marker in field Ref \(Port\): `
	Foreign thirdparty.Server // want `value Job holds a shell marker in field Foreign \(thirdparty.Server\): `
	Kind    Sealed
	Count   int
}

// ParseJob parses a Job.
func ParseJob(count int) (Job, error) {
	return Job{
		Next: nil, Err: nil, At: time.Now(), Run: nil, Done: nil, Any: nil, Do: nil, Ref: nil,
		Foreign: thirdparty.Server{Port: 1}, Kind: nil, Count: count,
	}, nil
}
