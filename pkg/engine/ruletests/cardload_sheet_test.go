package ruletests

import (
	. "animus-mundi/pkg/engine"
	"testing"
)

// T-0296: data errors the sheet loader reports (FR-DAT-002, FR-DAT-006).
// UnitHeader and ManeuverHeader come from enginetest.

// 9. The real sheets have none of these errors.
func TestLoadCards_RealSheetsHaveNoDataErrors(t *testing.T) {
	if _, err := LoadCards("../../../data/cards"); err != nil {
		t.Fatal(err)
	}
}
