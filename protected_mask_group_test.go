package gopdf

import (
	"bytes"
	"regexp"
	"strconv"
	"testing"
)

func startProtectionTestPdf(protected bool) *GoPdf {
	pdf := &GoPdf{}
	pdf.Start(Config{
		PageSize: *PageSizeA4,
		Protection: PDFProtectionConfig{
			UseProtection: protected,
			UserPass:      []byte("reader"),
			OwnerPass:     []byte("owner"),
		},
	})
	pdf.AddPage()
	return pdf
}

func TestMaskGroupInProtectedPDF(t *testing.T) {
	plain := maskGroupStream(t, false)
	if !bytes.Contains(plain, []byte(" Do")) {
		t.Fatalf("mask group does not draw the mask image: %q", plain)
	}
	if protected := maskGroupStream(t, true); !bytes.Equal(plain, protected) {
		t.Errorf("mask group is read as %q, want %q", protected, plain)
	}
}

// maskGroupStream returns the content of the mask group as a reader sees it.
func maskGroupStream(t *testing.T, protected bool) []byte {
	t.Helper()

	img, err := ImageHolderByPath("test/res/gopher01.jpg")
	if err != nil {
		t.Fatal(err)
	}
	mask, err := ImageHolderByPath("test/res/mask.png")
	if err != nil {
		t.Fatal(err)
	}
	opts := ImageOptions{X: 50, Y: 50, Rect: &Rect{W: 100, H: 100}}
	maskOpts := &MaskOptions{Holder: mask, ImageOptions: opts}
	opts.Mask = maskOpts

	pdf := startProtectionTestPdf(protected)
	if err := pdf.ImageByHolderWithOptions(img, opts); err != nil {
		t.Fatal(err)
	}
	data, err := pdf.GetBytesPdfReturnErr()
	if err != nil {
		t.Fatal(err)
	}

	groupRe := regexp.MustCompile(`(\d+) 0 obj\n<<\n\t/FormType 1\n(?:\t.*\n)*\t/Length (\d+)\n>>\nstream\n`)
	m := groupRe.FindSubmatchIndex(data)
	if m == nil {
		t.Fatal("mask group not found")
	}
	length, err := strconv.Atoi(string(data[m[4]:m[5]]))
	if err != nil {
		t.Fatal(err)
	}
	stream := data[m[1] : m[1]+length]
	if protected {
		stream = decryptForTest(t, pdf, data[m[2]:m[3]], stream)
	}
	return stream
}

func decryptForTest(t *testing.T, pdf *GoPdf, objID, data []byte) []byte {
	t.Helper()
	id, err := strconv.Atoi(string(objID))
	if err != nil {
		t.Fatal(err)
	}
	plain, err := rc4Cip(pdf.protection().objectkey(id), data)
	if err != nil {
		t.Fatal(err)
	}
	return plain
}
