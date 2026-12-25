package recordmethods

import "testing"

// fakeRow is a record a test file declares.
type fakeRow struct {
	ID int `db:"id"`
}

// Key is a method a test file declares on a test file's record.
func (f fakeRow) Key() int { // want `record fakeRow declares method Key: `
	return f.ID
}

// Describe is a method a test file declares on a record from the package.
func (b Body) Describe() string { // want `record Body declares method Describe: `
	return "body"
}

func TestSomething(t *testing.T) {
	_ = fakeRow{ID: 1}.Key()
	_ = Body{Urgent: false}.Describe()
}
