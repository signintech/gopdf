package gopdf

import "testing"

func TestSetFontRegisteredWithDecoration(t *testing.T) {
	var pdf GoPdf
	pdf.Start(Config{PageSize: *PageSizeA4})
	err := pdf.AddTTFFontWithOption("serif", "test/res/LiberationSerif-Regular.ttf", TtfOption{Style: Underline})
	if err != nil {
		t.Fatal(err)
	}
	if err := pdf.SetFontWithStyle("serif", Superscript, 12); err != nil {
		t.Fatal(err)
	}
	if pdf.curr.FontStyle != Superscript {
		t.Fatalf("got style %d, want only Superscript", pdf.curr.FontStyle)
	}
}

func TestIsFontAdded(t *testing.T) {
	var pdf GoPdf
	if pdf.IsFontAdded("serif", "") {
		t.Fatal("found a font before starting the document")
	}
	pdf.Start(Config{PageSize: *PageSizeA4})
	const path = "test/res/LiberationSerif-Regular.ttf"
	if err := pdf.AddTTFFont("serif", path); err != nil {
		t.Fatal(err)
	}
	if err := pdf.SetFont("serif", "U", 12); err != nil {
		t.Fatal(err)
	}
	if err := pdf.AddTTFFontWithOption("serif", path, TtfOption{Style: Bold | Underline}); err != nil {
		t.Fatal(err)
	}
	current := pdf.curr.FontISubset
	if !pdf.IsFontAdded("serif", "bu") || !pdf.IsFontAddedWithStyle("serif", Bold|Subscript) {
		t.Error("decorations should resolve to the registered bold face")
	}
	if pdf.IsFontAdded("serif", "BI") || pdf.IsFontAddedWithStyle("missing", Bold) {
		t.Error("found an unregistered face")
	}
	if pdf.curr.FontISubset != current || pdf.curr.FontSize != 12 || pdf.curr.FontStyle != Underline {
		t.Error("checking registration changed the current font")
	}
}
