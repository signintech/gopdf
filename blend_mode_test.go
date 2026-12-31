package gopdf

import (
	"bytes"
	"fmt"
	"testing"
)

func TestBlendModeGraphicsState(t *testing.T) {
	tests := []struct {
		name         string
		transparency Transparency
		want         string
	}{
		{"opaque with blend mode", Transparency{Alpha: 1, BlendModeType: Multiply}, "\t/ca 1.000\n\t/CA 1.000\n\t/BM /Multiply\n"},
		{"default blend mode", Transparency{Alpha: 0.5}, "\t/ca 0.500\n\t/CA 0.500\n\t/BM /Normal\n"},
		{"opaque and normal", Transparency{Alpha: 1, BlendModeType: NormalBlendMode}, ""},
		{"opaque with default blend mode", Transparency{Alpha: 1}, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var pdf GoPdf
			pdf.Start(Config{PageSize: *PageSizeA4})
			pdf.SetNoCompression()
			pdf.AddPage()
			if err := pdf.SetTransparency(tt.transparency); err != nil {
				t.Fatal(err)
			}
			pdf.Line(10, 10, 100, 100)

			data, err := pdf.GetBytesPdfReturnErr()
			if err != nil {
				t.Fatal(err)
			}
			if tt.want == "" {
				if bytes.Contains(data, []byte("/Type /ExtGState")) {
					t.Fatal("a default graphics state should not be written")
				}
				return
			}
			if !bytes.Contains(data, []byte("\t/Type /ExtGState\n"+tt.want+">>")) {
				t.Fatalf("missing graphics state %q", tt.want)
			}
			if use := fmt.Sprintf("/GS%d gs\n", pdf.curr.transparency.extGStateIndex); !bytes.Contains(data, []byte(use)) {
				t.Errorf("the line does not use the graphics state %q", use)
			}
		})
	}
}
