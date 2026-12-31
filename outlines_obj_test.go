package gopdf

import (
	"fmt"
	"strings"
	"testing"
)

// Strings in a protected PDF are encrypted, the titles of outlines too.
func TestOutlineTitleInProtectedPDF(t *testing.T) {
	var pdf GoPdf
	pdf.Start(Config{
		PageSize: *PageSizeA4,
		Protection: PDFProtectionConfig{
			UseProtection: true,
			UserPass:      []byte("user"),
			OwnerPass:     []byte("owner"),
		},
	})
	pdf.AddPage()
	pdf.AddOutline("Contents")
	pdf.AddOutlineWithPosition("Résumé 😀")
	out := string(pdf.GetBytesPdf())

	count := 0
	for i, obj := range pdf.pdfObjs {
		outline, ok := obj.(*OutlineObj)
		if !ok {
			continue
		}
		count++
		encrypted, err := rc4Cip(pdf.protection().objectkey(i+1), utf16BEWithBOM(outline.title))
		if err != nil {
			t.Fatal(err)
		}
		if want := fmt.Sprintf("/Title <%X>\n", encrypted); !strings.Contains(out, want) {
			t.Errorf("encrypted title of %q not found", outline.title)
		}
	}
	if count != 2 {
		t.Errorf("got %d outlines, want 2", count)
	}
}
