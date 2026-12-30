package gopdf

import (
	"errors"
	"fmt"
	"testing"
)

// TestTextWithoutFontReturnsError checks that writing or measuring text before
// a font is selected with SetFont returns ErrFontNotSet instead of panicking
// with a nil pointer dereference (issues #273 and #311).
func TestTextWithoutFontReturnsError(t *testing.T) {
	rect := &Rect{W: 100, H: 100}
	cases := []struct {
		name string
		call func(pdf *GoPdf) error
	}{
		{"Text", func(pdf *GoPdf) error {
			return pdf.Text("hi")
		}},
		{"Cell", func(pdf *GoPdf) error {
			return pdf.Cell(nil, "hi")
		}},
		{"CellWithOption", func(pdf *GoPdf) error {
			return pdf.CellWithOption(rect, "hi", CellOption{})
		}},
		{"MultiCell", func(pdf *GoPdf) error {
			return pdf.MultiCell(rect, "hi")
		}},
		{"MultiCellWithOption", func(pdf *GoPdf) error {
			return pdf.MultiCellWithOption(rect, "hi", CellOption{})
		}},
		{"MultiCellWithShaper", func(pdf *GoPdf) error {
			return pdf.MultiCellWithShaper(rect, "hi", CellOption{}, nil)
		}},
		{"IsFitMultiCell", func(pdf *GoPdf) error {
			_, _, err := pdf.IsFitMultiCell(rect, "hi")
			return err
		}},
		{"IsFitMultiCellWithNewline", func(pdf *GoPdf) error {
			_, _, err := pdf.IsFitMultiCellWithNewline(rect, "hi\nthere")
			return err
		}},
		{"SplitText", func(pdf *GoPdf) error {
			_, err := pdf.SplitText("hi", 100)
			return err
		}},
		{"SplitTextWithWordWrap", func(pdf *GoPdf) error {
			_, err := pdf.SplitTextWithWordWrap("hi there", 100)
			return err
		}},
		{"MeasureTextWidth", func(pdf *GoPdf) error {
			_, err := pdf.MeasureTextWidth("hi")
			return err
		}},
		{"MeasureCellHeightByText", func(pdf *GoPdf) error {
			_, err := pdf.MeasureCellHeightByText("hi")
			return err
		}},
		{"PlaceHolderText", func(pdf *GoPdf) error {
			return pdf.PlaceHolderText("total", 30)
		}},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			pdf := GoPdf{}
			pdf.Start(Config{PageSize: *PageSizeA4})
			pdf.AddPage()

			err := callWithoutPanic(func() error { return tc.call(&pdf) })
			if !errors.Is(err, ErrFontNotSet) {
				t.Fatalf("expected ErrFontNotSet, got %v", err)
			}
		})
	}
}

// TestTextAfterFailedSetFontReturnsError covers the case where SetFont fails
// (unknown family), so no font is selected yet.
func TestTextAfterFailedSetFontReturnsError(t *testing.T) {
	pdf := GoPdf{}
	pdf.Start(Config{PageSize: *PageSizeA4})
	pdf.AddPage()
	if err := pdf.SetFont("missing", "", 14); !errors.Is(err, ErrMissingFontFamily) {
		t.Fatalf("expected ErrMissingFontFamily, got %v", err)
	}

	err := callWithoutPanic(func() error { return pdf.Cell(nil, "hi") })
	if !errors.Is(err, ErrFontNotSet) {
		t.Fatalf("expected ErrFontNotSet, got %v", err)
	}
}

func callWithoutPanic(f func() error) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("panic: %v", r)
		}
	}()
	return f()
}
