// Command go-analyzer-no-mixed-struct-roles runs the nomixedstructroles analyzer. Run it on the
// pattern ./... to read the module's own packages, test files among them.
package main

import (
	"golang.org/x/tools/go/analysis/singlechecker"

	"github.com/ianflanagan1/go-analyzer-no-mixed-struct-roles/nomixedstructroles"
	"github.com/ianflanagan1/go-facts-struct-roles/structroles"
)

func main() {
	singlechecker.Main(nomixedstructroles.NewAnalyzer(structroles.NewAnalyzer()))
}
