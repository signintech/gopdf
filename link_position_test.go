package gopdf

import (
	"fmt"
	"strings"
	"testing"
)

// Links, anchors and outlines are placed from the top of their own page, which
// can have another height than Config.PageSize.
func TestLinkPositionOnPageWithOwnSize(t *testing.T) {
	const x, y, w, h = 10.0, 30.0, 40.0, 5.0

	for _, unit := range []int{UnitPT, UnitMM} {
		pdf := &GoPdf{}
		pdf.Start(Config{Unit: unit, PageSize: *PageSizeA4})
		smallPage := &Rect{W: 200, H: 100}

		var want []string
		for _, page := range []struct {
			name string
			size *Rect
		}{{"default", nil}, {"small", smallPage}, {"default again", nil}} {
			pdf.AddPageWithOption(PageOption{PageSize: page.size})
			height := PageSizeA4.H
			if page.size != nil {
				height = pdf.UnitsToPoints(page.size.H)
			}
			pdf.SetXY(x, y)
			pdf.SetAnchor(page.name)
			pdf.AddOutlineWithPosition(page.name)
			pdf.AddExternalLink("https://example.com/"+page.name, x, y, w, h)
			pdf.AddInternalLink(page.name, x, y, w, h)

			top := height - pdf.UnitsToPoints(y)
			rect := fmt.Sprintf("/Rect [%.2f %.2f %.2f %.2f]", pdf.UnitsToPoints(x), top,
				pdf.UnitsToPoints(x+w), top-pdf.UnitsToPoints(h))
			pageID := pdf.curr.IndexOfPageObj + 1
			want = append(want,
				fmt.Sprintf("%s /Border [0 0 0] /A <</S /URI /URI (https://example.com/%s)", rect, page.name),
				fmt.Sprintf("%s /Border [0 0 0] /Dest [%d 0 R /XYZ 0 %.2f null]", rect, pageID, top),
				fmt.Sprintf("/Dest [ %d 0 R /XYZ 90 %f 0 ]", pageID, top+20),
			)
		}

		out := string(pdf.GetBytesPdf())
		for _, s := range want {
			if !strings.Contains(out, s) {
				t.Errorf("unit %d: %q not found", unit, s)
			}
		}
	}
}
