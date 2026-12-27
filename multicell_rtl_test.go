package gopdf

import (
	"strings"
	"testing"
)

func newTestGoPdf(t *testing.T) *GoPdf {
	t.Helper()
	pdf := &GoPdf{}
	pdf.Start(Config{PageSize: *PageSizeA4})
	pdf.AddPage()
	if err := pdf.AddTTFFont("testfont", "test/res/LiberationSerif-Regular.ttf"); err != nil {
		t.Fatalf("AddTTFFont failed: %v", err)
	}
	if err := pdf.SetFont("testfont", "", 12); err != nil {
		t.Fatalf("SetFont failed: %v", err)
	}
	return pdf
}

func TestMultiCellWithShaperLogicalOrderAndCallback(t *testing.T) {
	pdf := newTestGoPdf(t)
	pdf.SetXY(20, 20)

	input := "alpha beta gamma delta epsilon zeta eta theta"
	var seen []string
	err := pdf.MultiCellWithShaper(&Rect{W: 90, H: 200}, input, func(line string) string {
		seen = append(seen, line)
		return line
	})
	if err != nil {
		t.Fatalf("MultiCellWithShaper failed: %v", err)
	}
	if len(seen) < 2 {
		t.Fatalf("expected wrapped multi-line input, got %d line(s): %q", len(seen), seen)
	}
	if !strings.Contains(seen[0], "alpha") {
		t.Errorf("expected first logical word 'alpha' on line 0, got %q", seen)
	}
	if !strings.Contains(seen[len(seen)-1], "theta") {
		t.Errorf("expected final logical word 'theta' on last line, got %q", seen)
	}
}

func TestMultiCellWithShaperEmptyAndSingleLine(t *testing.T) {
	pdf := newTestGoPdf(t)

	if err := pdf.MultiCellWithShaper(&Rect{W: 120, H: 80}, "", ToArabic); err != nil {
		t.Fatalf("empty text returned error: %v", err)
	}
	if err := pdf.MultiCellRTL(&Rect{W: 120, H: 80}, ""); err != nil {
		t.Fatalf("MultiCellRTL empty text returned error: %v", err)
	}

	var calls int
	if err := pdf.MultiCellWithShaper(&Rect{W: 200, H: 80}, "hello", func(s string) string {
		calls++
		return s
	}); err != nil {
		t.Fatalf("single-line text returned error: %v", err)
	}
	if calls != 1 {
		t.Errorf("expected shaper called once for single line, got %d", calls)
	}
}

func TestMultiCellWithShaperNilAndZeroWidthGuards(t *testing.T) {
	pdf := newTestGoPdf(t)
	if err := pdf.MultiCellWithShaper(nil, "hello", ToArabic); err == nil {
		t.Fatal("expected error for nil rectangle, got nil")
	}

	noFont := &GoPdf{}
	noFont.Start(Config{PageSize: *PageSizeA4})
	noFont.AddPage()
	if err := noFont.MultiCellWithShaper(&Rect{W: 120, H: 80}, "hello", ToArabic); err == nil {
		t.Fatal("expected error when font is not set, got nil")
	}

	if err := pdf.MultiCellWithShaper(&Rect{W: 0, H: 80}, "ab", nil); err != nil {
		t.Fatalf("unexpected error for zero width rectangle: %v", err)
	}
}
