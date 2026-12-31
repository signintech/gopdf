package gopdf

import (
	"bytes"
	"fmt"
	"log"
	"math"
	"testing"
)

func TestPlaceHolderTextPosition(t *testing.T) {
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	const width, amount = 50.0, "120.00"
	rows := []struct {
		font string
		x, y float64
	}{{"serif", 60, 30}, {"sans", 80, 50}}

	for _, unit := range []int{UnitPT, UnitMM} {
		var pdf GoPdf
		pdf.Start(Config{Unit: unit, PageSize: *PageSizeA4})
		pdf.AddPage()
		pdf.SetNoCompression()
		check(pdf.AddTTFFont("serif", "./test/res/LiberationSerif-Regular.ttf"))
		check(pdf.AddTTFFont("sans", "./examples/outline_example/Ubuntu-L.ttf"))
		for _, row := range rows {
			check(pdf.SetFont(row.font, "", 14))
			pdf.SetXY(row.x, row.y)
			check(pdf.PlaceHolderText("total", width))
			if got := pdf.GetX(); math.Abs(got-(row.x+width)) > 1e-6 {
				t.Errorf("unit %d: GetX() = %v, want %v", unit, got, row.x+width)
			}
			check(pdf.Text(" USD"))
		}
		// Refilling must align from each placeholder's original position.
		check(pdf.FillInPlaceHoldText("total", amount, Right))
		check(pdf.FillInPlaceHoldText("total", amount, Right))
		pdf.SetXY(30, 70)
		check(pdf.PlaceHolderText("note", width))
		check(pdf.FillInPlaceHoldText("note", "Draft", Right))
		check(pdf.FillInPlaceHoldText("note", "Paid", Left))

		data, err := pdf.GetBytesPdfReturnErr()
		check(err)
		checkPosition := func(x, y float64) {
			t.Helper()
			want := fmt.Sprintf("\n%.2f %.2f TD\n", pdf.UnitsToPoints(x), PageSizeA4.H-pdf.UnitsToPoints(y))
			if !bytes.Contains(data, []byte(want)) {
				t.Errorf("unit %d: missing text position %q", unit, want)
			}
		}
		checkPosition(30, 70)
		for _, row := range rows {
			check(pdf.SetFont(row.font, "", 14))
			textWidth, err := pdf.MeasureTextWidth(amount)
			check(err)
			checkPosition(row.x+width-textWidth, row.y)
			checkPosition(row.x+width, row.y)
		}
	}
}

func TestPlaceHolderText(t *testing.T) {
	err := initTesting()
	if err != nil {
		t.Error(err)
		return
	}

	pdf := GoPdf{}
	pdf.Start(Config{PageSize: *PageSizeA4})
	err = pdf.AddTTFFont("LiberationSerif-Regular", "./test/res/LiberationSerif-Regular.ttf")
	if err != nil {
		t.Error(err)
		return
	}

	for i := 0; i < 5; i++ {
		pdf.AddPage()
		err = pdf.SetFont("LiberationSerif-Regular", "", 14)
		if err != nil {
			log.Print(err.Error())
			return
		}
		pdf.Br(10)
		pdf.SetX(250)
		err := pdf.Text(fmt.Sprintf("%d of ", i+1))
		if err != nil {
			log.Print(err.Error())
			return
		}
		err = pdf.PlaceHolderText("totalnumber", 30) //<-- create PlaceHolder
		if err != nil {
			log.Print(err.Error())
			return
		}
		pdf.Br(20)

		err = pdf.SetFont("LiberationSerif-Regular", "", 11)
		if err != nil {
			log.Print(err.Error())
			return
		}
		pdf.Text("content content content content content contents...")
	}

	err = pdf.FillInPlaceHoldText("totalnumber", fmt.Sprintf("%d", 5), Left) //<-- fillin text to PlaceHolder
	if err != nil {
		log.Print(err.Error())
		return
	}

	pdf.WritePdf("./test/out/placeholder_text.pdf")
}

func TestPlaceHolderText2(t *testing.T) {
	err := initTesting()
	if err != nil {
		t.Error(err)
		return
	}

	pdf := GoPdf{}
	pdf.Start(Config{PageSize: *PageSizeA4})
	err = pdf.AddTTFFont("LiberationSerif-Regular", "./test/res/LiberationSerif-Regular.ttf")
	if err != nil {
		t.Error(err)
		return
	}

	for i := 0; i < 5; i++ {
		pdf.AddPage()
		err = pdf.SetFont("LiberationSerif-Regular", "", 14)
		if err != nil {
			log.Print(err.Error())
			return
		}
		pdf.Br(10)
		pdf.SetX(250)
		pdf.Text("page")
		pagenumberPH := fmt.Sprintf("pagenumber_%d", i)
		err = pdf.PlaceHolderText(pagenumberPH, 20) //<-- create PlaceHolder
		if err != nil {
			log.Print(err.Error())
			return
		}

		err := pdf.Text("of")
		if err != nil {
			log.Print(err.Error())
			return
		}
		err = pdf.PlaceHolderText("totalnumber", 20) //<-- create PlaceHolder
		if err != nil {
			log.Print(err.Error())
			return
		}
		pdf.Br(20)

		err = pdf.SetFont("LiberationSerif-Regular", "", 11)
		if err != nil {
			log.Print(err.Error())
			return
		}
		pdf.Text("content content content content content contents...")

		err = pdf.FillInPlaceHoldText(pagenumberPH, fmt.Sprintf("%d", i+1), Center) //<-- fillin text to PlaceHolder
		if err != nil {
			log.Print(err.Error())
			return
		}

	}

	err = pdf.FillInPlaceHoldText("totalnumber", fmt.Sprintf("%d", 5), Center) //<-- fillin text to PlaceHolder
	if err != nil {
		log.Print(err.Error())
		return
	}

	pdf.WritePdf("./test/out/placeholder_text_2.pdf")
}
