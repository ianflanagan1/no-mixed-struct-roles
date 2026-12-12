// Package collection declares values, pinned by their parse functions, that hold collections.
package collection

// Names is a named slice.
type Names []string

// Team holds slices and maps.
type Team struct {
	Members []string          // want `value Team holds a collection in field Members: a value holds no slice or map; hold an array or another value instead, or move the field to a shell`
	Scores  map[string]int    // want `value Team holds a collection in field Scores: a value holds no slice or map; `
	Aliases Names             // want `value Team holds a collection in field Aliases: a value holds no slice or map; `
	Grid    [2][]int          // want `value Team holds a collection in field Grid: a value holds no slice or map; `
	Inline  struct{ L []int } // want `value Team holds a collection in field L: a value holds no slice or map; `
	Size    [3]int
}

// ParseTeam parses a Team.
func ParseTeam(members []string) (Team, error) {
	return Team{
		Members: members,
		Scores:  map[string]int{},
		Aliases: Names{},
		Grid:    [2][]int{},
		Inline:  struct{ L []int }{L: []int{}},
		Size:    [3]int{1, 2, 3},
	}, nil
}
