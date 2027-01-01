package gopdf

import (
	"math"
	"testing"
)

func TestIsFitMultiCellWithNewlineCountsBlankLines(t *testing.T) {
	pdf := &GoPdf{}
	pdf.Start(Config{PageSize: *PageSizeA4})
	if err := pdf.AddTTFFont("LiberationSerif-Regular", "./test/res/LiberationSerif-Regular.ttf"); err != nil {
		t.Fatal(err)
	}
	if err := pdf.SetFont("LiberationSerif-Regular", "", 14); err != nil {
		t.Fatal(err)
	}
	pdf.AddPage()
	lineHeight, err := pdf.MeasureCellHeightByText("a")
	if err != nil {
		t.Fatal(err)
	}

	// The number of lines is what SplitText, and so MultiCellWithOption, draws.
	for _, text := range []string{"a\nb", "a\n\nb", "\na", "a\n", "a\n\n", "\n"} {
		lines, err := pdf.SplitText(text, 100)
		if err != nil {
			t.Fatal(err)
		}
		want := float64(len(lines)) * lineHeight

		ok, height, err := pdf.IsFitMultiCellWithNewline(&Rect{W: 100, H: 500}, text)
		if err != nil {
			t.Fatal(err)
		}
		if !ok || math.Abs(height-want) > 0.001 {
			t.Errorf("%q: got ok=%v height=%v, want true %v", text, ok, height, want)
		}
	}

	// Three lines do not fit in a rectangle two lines high.
	ok, _, err := pdf.IsFitMultiCellWithNewline(&Rect{W: 100, H: lineHeight * 2.5}, "a\n\nb")
	if err != nil {
		t.Fatal(err)
	}
	if ok {
		t.Error(`"a\n\nb" should not fit in two and a half lines`)
	}
}
