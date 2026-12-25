package nomixedstructroles_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/ianflanagan1/go-facts-struct-roles/structroles"

	"github.com/ianflanagan1/go-analyzer-no-mixed-struct-roles/nomixedstructroles"
)

// Fixtures live under testdata/src at dotted import paths, such as
// example.com/record, so that they don't count as the standard library's.
// The fixtures under example.com are the project's own; other.org/thirdparty
// stands for another module.

func run(t *testing.T, pkg string) {
	t.Helper()
	analysistest.Run(t, analysistest.TestData(), nomixedstructroles.NewAnalyzer(structroles.NewAnalyzer()), pkg)
}

func TestAValueWithAnUnexportedOrBlankFieldIsReported(t *testing.T) {
	run(t, "example.com/unexportedfield")
}

func TestAValueHoldingASliceOrMapIsReported(t *testing.T) {
	run(t, "example.com/collection")
}

func TestAValuePinnedByItsParseFunctionHoldingAShellMarkerIsReported(t *testing.T) {
	run(t, "example.com/shellmarker")
}

func TestAValueByShapeWithoutAParseFunctionIsReported(t *testing.T) {
	run(t, "example.com/noparse")
}

func TestAValueByShapeDeclaredInsideAFunctionIsReported(t *testing.T) {
	run(t, "example.com/localvalue")
}

func TestARecordFieldWithoutATagUnexportedOrHoldingAProjectTypeOtherThanARecordIsReported(t *testing.T) {
	run(t, "example.com/record")
}

func TestARecordThatDeclaresAMethodIsReportedAtEachMethod(t *testing.T) {
	run(t, "example.com/recordmethods")
}

func TestARecordHoldingForeignTypesOtherRecordsAndTheirPointersSlicesAndMapsIsNotReported(t *testing.T) {
	run(t, "example.com/recordallowed")
}

func TestAPackageDeclaringAValueBesideAShellOrRecordIsReportedAtEachValue(t *testing.T) {
	run(t, "example.com/mixedpackage")
}

func TestAGenericValueInstantiatedWithATypeArgumentThatIsNotValueSafeIsReported(t *testing.T) {
	run(t, "example.com/instantiation")
}

func TestAShellMayHoldAnything(t *testing.T) {
	run(t, "example.com/shellallowed")
}

func TestAPackageDeclaringShellsBesideRecordsIsNotReported(t *testing.T) {
	run(t, "example.com/shellsandrecords")
}

func TestEmptyStructsBelongToNoRoleAndAValueMayHoldThem(t *testing.T) {
	run(t, "example.com/emptystruct")
}

func TestAnImportedStructsClassComesFromItsPackageEvenWithAnUnexportedParseFunction(t *testing.T) {
	run(t, "example.com/crossing")
}

func TestARecordHoldingAnImportedValueOrShellIsReported(t *testing.T) {
	run(t, "example.com/crossingrecord")
}

func TestAParseFunctionInATestFileDoesNotCountAndATestFilesStructsAreReported(t *testing.T) {
	run(t, "example.com/testfiles")
}

// The standard library's packages here have no comment that analysistest
// would read as a want expectation, as runtime's and time's do.
func TestTheStandardLibrarysOwnCodeIsNotReported(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), nomixedstructroles.NewAnalyzer(structroles.NewAnalyzer()), "flag", "strconv")
}
