// Package nomixedstructroles reports struct types the project declares that
// mix the roles go-facts-struct-roles classifies them into: values,
// records and shells.
//
// It reports:
//   - a value struct with an unexported or blank field;
//   - a value struct holding a collection, a slice or map;
//   - a value struct, one a parse function pins as a value, holding a shell
//     marker;
//   - a struct that is a value by shape (no tags, no shell marker, no
//     collection, no pointer-receiver method) but has no parse function;
//   - a record field with no tag or an empty one, an unexported or blank
//     record field, and a record field holding a project type that isn't a
//     record or an empty struct, through unnamed and project named
//     pointers, slices, maps and arrays;
//   - a method of a record, with a value or a pointer receiver, at its
//     declaration, since a record holds only plain data;
//   - a value struct in a package that also declares a shell or a record,
//     at each value struct's declaration;
//   - an instantiation of a generic project value struct with a type
//     argument that isn't value-safe, spelled out (Pair[[]int, int]) or
//     made by instantiating a generic function whose parameters or results
//     hold one.
//
// Empty structs belong to no role: no rule applies to them, a value or
// record may hold them, and they don't make a package mixed. A shell may
// hold anything. A struct declared in a _test.go file is reported like any
// other, and a parse function in one doesn't count.
//
// It reports in every package it is run on except the standard library's,
// whose code is the language's own implementation.
package nomixedstructroles

import (
	"errors"
	"flag"

	"golang.org/x/tools/go/analysis"

	"github.com/ianflanagan1/go-facts-struct-roles/structroles"
)

// NewAnalyzer returns the analyzer. structrolesAnalyzer is the analyzer structroles.NewAnalyzer returns.
// A program that runs this analyzer beside others built on struct-roles
// passes each of them the same one, since only one analyzer in a program
// may register struct-roles' fact type.
func NewAnalyzer(structrolesAnalyzer *analysis.Analyzer) *analysis.Analyzer {
	return &analysis.Analyzer{
		Name:             "nomixedstructroles",
		Doc:              `reports struct types that mix the roles of a value, a record and a shell, and packages that declare values beside shells or records`,
		Requires:         []*analysis.Analyzer{structrolesAnalyzer},
		URL:              "",
		Flags:            *flag.NewFlagSet("nomixedstructroles", flag.ContinueOnError),
		RunDespiteErrors: false,
		ResultType:       nil,
		FactTypes:        nil,
		Run: func(pass *analysis.Pass) (any, error) {
			res, ok := pass.ResultOf[structrolesAnalyzer].(structroles.Result)
			if !ok {
				return nil, errors.New("nomixedstructroles: no structroles result")
			}
			c := checker{Pass: pass, Roles: res}
			c.checkStructs()
			c.checkInstances()
			return nil, nil
		},
	}
}
