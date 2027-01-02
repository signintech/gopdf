package gopdf

import (
	"fmt"
	"strings"
	"testing"
)

// A top-level outline added after a nested one must point back to its sibling,
// not to the child that was added just before it.
func TestOutlineNodesParsePrev(t *testing.T) {
	pdf := &GoPdf{}
	pdf.Start(Config{PageSize: *PageSizeA4})
	pdf.AddPage()

	first := pdf.AddOutlineWithPosition("first")
	child := pdf.AddOutlineWithPosition("child")
	second := pdf.AddOutlineWithPosition("second")

	OutlineNodes{
		{Obj: first, Children: []*OutlineNode{{Obj: child}}},
		{Obj: second},
	}.Parse()

	if second.prev != first.GetIndex() {
		t.Errorf("second.prev = %d, want %d", second.prev, first.GetIndex())
	}
	if first.next != second.GetIndex() {
		t.Errorf("first.next = %d, want %d", first.next, second.GetIndex())
	}
}

// Top-level outlines from AddOutline, AddOutlineWithPosition, and OutlineNodes.Parse
// must set /Parent to the 1-based /Type /Outlines object, not /Type /Pages.
func TestTopLevelOutlineParentPointsToOutlinesObj(t *testing.T) {
	t.Run("AddOutline", func(t *testing.T) {
		pdf := &GoPdf{}
		pdf.Start(Config{PageSize: *PageSizeA4})
		pdf.AddPage()
		pdf.AddOutline("top")

		outlinesID := pdf.indexOfOutlinesObj + 1
		if pdf.outlines.lastObj.parent != outlinesID {
			t.Fatalf("top.parent = %d, want %d", pdf.outlines.lastObj.parent, outlinesID)
		}

		data, err := pdf.GetBytesPdfReturnErr()
		if err != nil {
			t.Fatal(err)
		}
		out := string(data)
		wantOutlinesObj := fmt.Sprintf("%d 0 obj\n<<\n\t/Type /Outlines\n", outlinesID)
		if !strings.Contains(out, wantOutlinesObj) {
			t.Fatalf("PDF missing %q", wantOutlinesObj)
		}
		wantParent := fmt.Sprintf("  /Parent %d 0 R\n", outlinesID)
		if !strings.Contains(out, wantParent) {
			t.Fatalf("PDF missing top-level outline %q", wantParent)
		}
	})

	t.Run("AddOutlineWithPosition and OutlineNodes.Parse", func(t *testing.T) {
		pdf := &GoPdf{}
		pdf.Start(Config{PageSize: *PageSizeA4})
		pdf.AddPage()

		first := pdf.AddOutlineWithPosition("first")
		child := pdf.AddOutlineWithPosition("child")
		second := pdf.AddOutlineWithPosition("second")

		OutlineNodes{
			{Obj: first, Children: []*OutlineNode{{Obj: child}}},
			{Obj: second},
		}.Parse()

		outlinesID := pdf.indexOfOutlinesObj + 1
		if first.parent != outlinesID {
			t.Errorf("first.parent = %d, want %d", first.parent, outlinesID)
		}
		if second.parent != outlinesID {
			t.Errorf("second.parent = %d, want %d", second.parent, outlinesID)
		}
		if child.parent != first.GetIndex() {
			t.Errorf("child.parent = %d, want %d", child.parent, first.GetIndex())
		}

		data, err := pdf.GetBytesPdfReturnErr()
		if err != nil {
			t.Fatal(err)
		}
		out := string(data)
		wantOutlinesObj := fmt.Sprintf("%d 0 obj\n<<\n\t/Type /Outlines\n", outlinesID)
		if !strings.Contains(out, wantOutlinesObj) {
			t.Fatalf("PDF missing %q", wantOutlinesObj)
		}
		wantTopParent := fmt.Sprintf("  /Parent %d 0 R\n", outlinesID)
		if got := strings.Count(out, wantTopParent); got != 2 {
			t.Errorf("count(%q) = %d, want 2", wantTopParent, got)
		}
		wantChildParent := fmt.Sprintf("  /Parent %d 0 R\n", first.GetIndex())
		if got := strings.Count(out, wantChildParent); got != 1 {
			t.Errorf("count(%q) = %d, want 1", wantChildParent, got)
		}
		for _, top := range []*OutlineObj{first, second} {
			objHeader := fmt.Sprintf("%d 0 obj\n<<\n  /Parent %d 0 R\n", top.GetIndex(), outlinesID)
			if !strings.Contains(out, objHeader) {
				t.Errorf("top-level outline %d missing expected header %q", top.GetIndex(), objHeader)
			}
		}
	})
}
