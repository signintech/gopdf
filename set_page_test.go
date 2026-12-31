package gopdf

import (
	"fmt"
	"regexp"
	"strings"
	"testing"
)

// After SetPage, everything goes to that page and is placed from its own top.
func TestSetPage(t *testing.T) {
	pdf := &GoPdf{}
	pdf.Start(Config{PageSize: *PageSizeA4})
	pdf.SetNoCompression()
	pdf.SetLineWidth(2) // before the first page, belongs to no page

	small := &Rect{W: 200, H: 100}
	pageIDs := make([]int, 4)
	for i, size := range []*Rect{nil, small, nil, small} {
		pdf.AddPageWithOption(PageOption{PageSize: size})
		pageIDs[i] = pdf.curr.IndexOfPageObj + 1
		if i > 0 { // the first page is still empty, like one kept for a table of contents
			pdf.Line(0, 0, 1, 1)
		}
	}

	for i, height := range []float64{PageSizeA4.H, small.H, PageSizeA4.H} {
		if err := pdf.SetPage(i + 1); err != nil {
			t.Fatal(err)
		}
		name := fmt.Sprintf("page%d", i+1)
		x := float64(10 * (i + 1))
		pdf.SetXY(x, 30)
		pdf.Line(x, 30, x+5, 30)
		pdf.AddExternalLink("https://example.com/"+name, x, 30, 40, 5)
		pdf.SetAnchor(name)
		pdf.AddOutlineWithPosition(name)

		out := string(pdf.GetBytesPdf())
		page := pdfObject(t, out, fmt.Sprint(pageIDs[i]))
		if content := referredObject(t, out, page, `/Contents\s+(\d+) 0 R\s*\n`); !strings.Contains(content,
			fmt.Sprintf("%.2f %.2f m %.2f %.2f l", x, height-30, x+5, height-30)) {
			t.Errorf("%s: line not found in %q", name, content)
		}
		if link := referredObject(t, out, page, `/Annots \[(\d+) 0 R \]`); !strings.Contains(link, name) ||
			!strings.Contains(link, fmt.Sprintf("/Rect [%.2f %.2f ", x, height-30)) {
			t.Errorf("%s: got link %q", name, link)
		}
		if anchor := pdf.anchors[name]; anchor.page+1 != pageIDs[i] {
			t.Errorf("%s: anchor is on object %d, want %d", name, anchor.page+1, pageIDs[i])
		}
		if want := fmt.Sprintf("/Dest [ %d 0 R /XYZ 90 %f 0 ]", pageIDs[i], height-10); !strings.Contains(out, want) {
			t.Errorf("%s: outline %q not found", name, want)
		}
	}

	for _, pageno := range []int{0, 5} {
		if err := pdf.SetPage(pageno); err == nil {
			t.Errorf("SetPage(%d) returned no error", pageno)
		}
	}
}

func pdfObject(t *testing.T, out, id string) string {
	t.Helper()
	start := strings.Index(out, "\n"+id+" 0 obj\n")
	if start < 0 {
		t.Fatalf("object %s not found", id)
	}
	obj := out[start:]
	return obj[:strings.Index(obj, "endobj\n")]
}

// referredObject returns the only object that obj refers to with pattern.
func referredObject(t *testing.T, out, obj, pattern string) string {
	t.Helper()
	m := regexp.MustCompile(pattern).FindStringSubmatch(obj)
	if m == nil {
		t.Errorf("no match for %s in %q", pattern, obj)
		return ""
	}
	return pdfObject(t, out, m[1])
}
