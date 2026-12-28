package gopdf

import (
	"math"
	"testing"
)

// Margins are stored in points; SetNewY and friends must not mix them with
// values returned in the document unit.
func TestSetNewYUsesDocumentUnit(t *testing.T) {
	calls := map[string]func(pdf *GoPdf, y, h float64){
		"SetNewY":           func(pdf *GoPdf, y, h float64) { pdf.SetNewY(y, h) },
		"SetNewYIfNoOffset": func(pdf *GoPdf, y, h float64) { pdf.SetNewYIfNoOffset(y, h) },
		"SetNewXY":          func(pdf *GoPdf, y, h float64) { pdf.SetNewXY(y, 10, h) },
	}
	for name, call := range calls {
		t.Run(name, func(t *testing.T) {
			pdf := &GoPdf{}
			pdf.Start(Config{Unit: UnitMM, PageSize: Rect{W: 210, H: 297}})
			pdf.SetMargins(10, 20, 10, 30)
			pdf.AddPage()

			// Ends at 260mm, inside the 267mm limit: same page.
			pdf.SetY(250)
			call(pdf, 250, 10)
			if n := pdf.GetNumberOfPages(); n != 1 {
				t.Fatalf("pages = %d, want 1", n)
			}

			// Ends at 280mm, inside the bottom margin: new page, y at the top margin.
			pdf.SetY(270)
			call(pdf, 270, 10)
			if n := pdf.GetNumberOfPages(); n != 2 {
				t.Fatalf("pages = %d, want 2", n)
			}
			if y := pdf.GetY(); math.Abs(y-20) > 0.001 {
				t.Errorf("GetY() = %v, want 20", y)
			}
		})
	}
}
