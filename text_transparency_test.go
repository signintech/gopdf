package gopdf

import (
	"fmt"
	"regexp"
	"strings"
	"testing"
)

func TestTextTransparency(t *testing.T) {
	var pdf GoPdf
	pdf.Start(Config{PageSize: *PageSizeA4})
	pdf.AddPage()
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	check(pdf.AddTTFFont("serif", "./test/res/LiberationSerif-Regular.ttf"))
	check(pdf.SetFont("serif", "", 14))
	setAlpha := func(alpha float64) string {
		t.Helper()
		check(pdf.SetTransparency(Transparency{Alpha: alpha, BlendModeType: NormalBlendMode}))
		return fmt.Sprintf("q /GS%d gs BT ET Q", pdf.curr.transparency.extGStateIndex)
	}

	// Adjacent calls can share a text object only while the graphics state matches.
	check(pdf.Text("A"))
	first := setAlpha(0.1)
	check(pdf.Text("B"))
	setAlpha(0.1)
	check(pdf.Text("C"))
	second := setAlpha(0.5)
	check(pdf.Text("D"))
	pdf.ClearTransparency()
	check(pdf.Text("E"))

	// The placeholder should use the state at placement, not at fill time.
	setAlpha(0.1)
	check(pdf.PlaceHolderText("number", 30))
	pdf.ClearTransparency()
	check(pdf.FillInPlaceHoldText("number", "1", Left))

	var buf strings.Builder
	check(pdf.getContent().listCache.write(&buf, nil))
	ops := regexp.MustCompile("(?m)^(q|Q|/GS[0-9]+ gs|BT|ET)$")
	got := strings.Join(ops.FindAllString(buf.String(), -1), " ")
	want := "BT ET " + first + " " + second + " BT ET " + first
	if got != want {
		t.Fatalf("text graphics states:\n got %s\nwant %s", got, want)
	}
}
