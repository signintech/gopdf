package gopdf

import "testing"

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
