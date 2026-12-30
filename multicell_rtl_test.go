package gopdf

import (
	"bytes"
	"compress/zlib"
	"errors"
	"strings"
	"testing"
)

func newTestGoPdfWithFont(t *testing.T, fontPath string, opt *TtfOption) *GoPdf {
	t.Helper()
	pdf := &GoPdf{}
	pdf.Start(Config{PageSize: *PageSizeA4})
	pdf.SetCompressLevel(zlib.NoCompression)
	pdf.AddPage()
	var err error
	if opt != nil {
		err = pdf.AddTTFFontWithOption("testfont", fontPath, *opt)
	} else {
		err = pdf.AddTTFFont("testfont", fontPath)
	}
	if err != nil {
		t.Fatalf("AddTTFFont(%s) failed: %v", fontPath, err)
	}
	if err := pdf.SetFont("testfont", "", 12); err != nil {
		t.Fatalf("SetFont failed: %v", err)
	}
	return pdf
}

func TestMultiCellWithShaperArabicTopToBottomOrderAndPDFBytes(t *testing.T) {
	pdf := newTestGoPdfWithFont(t, "examples/arabic/Amiri-Regular.ttf", nil)
	pdf.SetXY(30, 40)

	input := "السطر الأول من الفاتورة يحتوي على تفاصيل العميل والسطر الثاني يحتوي على المبلغ الإجمالي شامل الضريبة"
	var seen []string
	err := pdf.MultiCellWithShaper(&Rect{W: 160, H: 200}, input, CellOption{Align: Right | Top}, func(line string) string {
		seen = append(seen, line)
		return ToArabic(line)
	})
	if err != nil {
		t.Fatalf("MultiCellWithShaper failed: %v", err)
	}
	if len(seen) < 3 {
		t.Fatalf("expected >= 3 wrapped Arabic lines, got %d: %q", len(seen), seen)
	}
	if !strings.Contains(seen[0], "الأول") {
		t.Errorf("expected first logical phrase 'الأول' on line 0, got %q", seen)
	}
	if !strings.Contains(seen[len(seen)-1], "الضريبة") {
		t.Errorf("expected final logical word 'الضريبة' on last line, got %q", seen)
	}
	if pdf.GetX() != 30 {
		t.Errorf("expected X restored to 30, got %.2f", pdf.GetX())
	}
	if pdf.GetY() <= 40 {
		t.Errorf("expected Y to advance past 40, got %.2f", pdf.GetY())
	}

	raw, err := pdf.GetBytesPdfReturnErr()
	if err != nil {
		t.Fatalf("GetBytesPdfReturnErr failed: %v", err)
	}
	if !bytes.HasPrefix(raw, []byte("%PDF-1.7")) {
		t.Fatalf("expected valid PDF header")
	}
	if !bytes.Contains(raw, []byte(">] TJ")) {
		t.Errorf("expected rendered TJ text operators in PDF content stream")
	}
	if !bytes.Contains(raw, []byte("/ToUnicode")) {
		t.Errorf("expected /ToUnicode CMap in PDF")
	}
}

func TestMultiCellWithShaperMixedAlignmentAndFloatRight(t *testing.T) {
	pdf := newTestGoPdfWithFont(t, "examples/arabic/Amiri-Regular.ttf", nil)
	pdf.SetXY(25, 50)

	input := `Added the label "مرحبا" to header.tsx, then ran the tests.`
	var calls int
	err := pdf.MultiCellWithShaper(
		&Rect{W: 180, H: 120},
		input,
		CellOption{Align: Left | Top, Float: Right},
		func(line string) string {
			calls++
			return strings.ReplaceAll(line, "مرحبا", ToArabic("مرحبا"))
		},
	)
	if err != nil {
		t.Fatalf("MultiCellWithShaper failed: %v", err)
	}
	if calls < 2 {
		t.Fatalf("expected wrapped mixed input (>= 2 calls), got %d", calls)
	}
	if pdf.GetX() != 205 {
		t.Errorf("expected Float: Right to move X to 205 (25+180), got %.2f", pdf.GetX())
	}
	if pdf.GetY() != 50 {
		t.Errorf("expected Float: Right to restore Y to 50, got %.2f", pdf.GetY())
	}

	raw, err := pdf.GetBytesPdfReturnErr()
	if err != nil {
		t.Fatalf("GetBytesPdfReturnErr failed: %v", err)
	}
	if !bytes.Contains(raw, []byte(">] TJ")) {
		t.Errorf("expected rendered TJ text operators in PDF content stream")
	}
}

func TestMultiCellWithShaperHeightTruncationAndUnbounded(t *testing.T) {
	input := "alpha beta gamma delta epsilon zeta eta theta iota kappa"

	// H > 0 truncates and does not invoke shaper for dropped lines.
	pdfTrunc := newTestGoPdfWithFont(t, "test/res/LiberationSerif-Regular.ttf", nil)
	pdfTrunc.SetXY(20, 20)
	var truncCalls int
	if err := pdfTrunc.MultiCellWithShaper(&Rect{W: 80, H: 25}, input, CellOption{Align: Left | Top}, func(line string) string {
		truncCalls++
		return line
	}); err != nil {
		t.Fatalf("truncated MultiCellWithShaper failed: %v", err)
	}
	if truncCalls == 0 {
		t.Fatalf("expected at least 1 rendered line for H=25, got 0")
	}

	// H <= 0 disables height clipping and renders all wrapped lines.
	pdfFull := newTestGoPdfWithFont(t, "test/res/LiberationSerif-Regular.ttf", nil)
	pdfFull.SetXY(20, 20)
	var fullCalls int
	if err := pdfFull.MultiCellWithShaper(&Rect{W: 80, H: 0}, input, CellOption{Align: Left | Top}, func(line string) string {
		fullCalls++
		return line
	}); err != nil {
		t.Fatalf("unbounded MultiCellWithShaper failed: %v", err)
	}
	if fullCalls <= truncCalls {
		t.Errorf("expected H=0 (%d lines) to render more lines than H=25 (%d lines)", fullCalls, truncCalls)
	}
}

func TestMultiCellWithShaperNoDoubleAddCharsInRenderLoop(t *testing.T) {
	var missingCount int
	pdf := newTestGoPdfWithFont(t, "test/res/LiberationSerif-Regular.ttf", &TtfOption{
		OnGlyphNotFound: func(r rune) {
			if r == '\u2603' {
				missingCount++
			}
		},
	})
	pdf.SetXY(20, 20)

	// Input is pure ASCII so SplitTextWithOption does not see U+2603.
	// Shaper injects one missing rune U+2603; hoisting lineHeight ensures
	// CellWithOption calls AddChars only once per line (exact count == 1).
	err := pdf.MultiCellWithShaper(&Rect{W: 200, H: 80}, "hello", CellOption{Align: Left | Top}, func(line string) string {
		return line + "\u2603"
	})
	if err != nil {
		t.Fatalf("MultiCellWithShaper failed: %v", err)
	}
	if missingCount != 1 {
		t.Errorf("expected OnGlyphNotFound called exactly once for shaper-injected rune, got %d", missingCount)
	}
}

func TestMultiCellWithShaperGuardsAndBoundaries(t *testing.T) {
	pdf := newTestGoPdfWithFont(t, "test/res/LiberationSerif-Regular.ttf", nil)

	if err := pdf.MultiCellWithShaper(&Rect{W: 120, H: 80}, "", CellOption{}, ToArabic); err != nil {
		t.Fatalf("empty text returned error: %v", err)
	}
	if err := pdf.MultiCellWithShaper(nil, "hello", CellOption{}, nil); err == nil {
		t.Fatal("expected error for nil rectangle, got nil")
	}

	noFont := &GoPdf{}
	noFont.Start(Config{PageSize: *PageSizeA4})
	noFont.AddPage()
	if err := noFont.MultiCellWithShaper(&Rect{W: 120, H: 80}, "hello", CellOption{}, nil); !errors.Is(err, ErrFontNotSet) {
		t.Fatalf("expected ErrFontNotSet when font is not set, got %v", err)
	}

	if err := pdf.MultiCellWithShaper(&Rect{W: 0, H: 80}, "ab", CellOption{}, nil); err != nil {
		t.Fatalf("unexpected error for zero width rectangle: %v", err)
	}

	y0 := pdf.GetY()
	if err := pdf.MultiCellWithShaper(&Rect{W: 120, H: 80}, "hello", CellOption{}, func(string) string {
		return ""
	}); err != nil {
		t.Fatalf("shaper returning empty string failed: %v", err)
	}
	if pdf.GetY() <= y0 {
		t.Errorf("expected Y to advance even when shaper returns empty string")
	}
}
