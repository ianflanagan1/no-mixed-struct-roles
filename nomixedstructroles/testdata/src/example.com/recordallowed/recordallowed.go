// Package recordallowed declares records that hold only what a record may hold, and must pass.
package recordallowed

import (
	"encoding/json"
	"time"

	"other.org/thirdparty"
)

// Item is a record.
type Item struct {
	SKU string `json:"sku"`
}

// Items is a project named slice of records, which a record may hold.
type Items []Item

// idle is an empty struct.
type idle struct{}

// Order is a record holding built-in, standard-library and other modules'
// types, other records, and pointers, slices and maps of these.
type Order struct {
	ID       int                    `json:"id"`
	Note     *string                `json:"note"`
	Tags     []string               `json:"tags"`
	Attrs    map[string]string      `json:"attrs"`
	At       time.Time              `json:"at"`
	Raw      json.RawMessage        `json:"raw"`
	Server   thirdparty.Server      `json:"server"`
	Port     *thirdparty.Port       `json:"port"`
	First    Item                   `json:"first"`
	Others   []Item                 `json:"others"`
	ByID     map[string]*Item       `json:"by_id"`
	Grouped  Items                  `json:"grouped"`
	Fixed    [2]Item                `json:"fixed"`
	Nothing  idle                   `json:"nothing"`
	Extra    any                    `json:"extra"`
	Callback func(int) error        `json:"-"`
	Nested   map[string][]*[2]Items `json:"nested"`
}
