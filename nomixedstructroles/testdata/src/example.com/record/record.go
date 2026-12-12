// Package record declares records with fields that a record must not have.
package record

// Port is a project named int, a value type.
type Port int

// Handler is a shell.
type Handler struct {
	Next *Handler
}

// Status is a project interface.
type Status interface{ Name() string }

// Row is a record that passes.
type Row struct {
	ID int `db:"id"`
}

// Body is a record with untagged, empty-tagged and unexported fields.
type Body struct {
	Name  string `json:"name"`
	Age   int    // want `record Body has field Age with no tag: tag every field of a record with what it is called outside \(json, db, arg\)`
	Email string ``             // want `record Body has field Email with no tag: `
	count int    `json:"count"` // want `record Body has unexported field count: export it; every field of a record is exported`
	Meta  struct {
		Kind string `json:"kind"`
		Size int    // want `record Body has field Size with no tag: `
	} `json:"meta"`
}

// Holder is a record with fields that hold project types other than records.
type Holder struct {
	Port    Port            `json:"port"`    // want `record Holder has field Port holding Port, a project value type: a record holds only built-in, standard-library and other modules' types and other records, and slices, maps and pointers of these; have its adapter convert to and from project types`
	Ports   []Port          `json:"ports"`   // want `record Holder has field Ports holding Port, a project value type: `
	ByName  map[string]Port `json:"by_name"` // want `record Holder has field ByName holding Port, a project value type: `
	Handler *Handler        `json:"handler"` // want `record Holder has field Handler holding Handler, a project shell struct: `
	Status  Status          `json:"status"`  // want `record Holder has field Status holding Status, a project type that isn't a record: `
	Rows    []Row           `json:"rows"`
}
