package gopdf

import (
	"bytes"
	"compress/zlib"
	"errors"
	"io"
	"log"
	"os"
	"reflect"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"testing"

	"github.com/phpdave11/gofpdi"
)

func BenchmarkPdfWithImageHolder(b *testing.B) {

	err := initTesting()
	if err != nil {
		b.Error(err)
		return
	}

	pdf := GoPdf{}
	pdf.Start(Config{PageSize: *PageSizeA4})
	pdf.AddPage()
	err = pdf.AddTTFFont("LiberationSerif-Regular", "./test/res/LiberationSerif-Regular.ttf")
	if err != nil {
		b.Error(err)
		return
	}

	err = pdf.SetFont("LiberationSerif-Regular", "", 14)
	if err != nil {
		log.Print(err.Error())
		return
	}

	bytesOfImg, err := os.ReadFile("./test/res/chilli.jpg")
	if err != nil {
		b.Error(err)
		return
	}

	imgH, err := ImageHolderByBytes(bytesOfImg)
	if err != nil {
		b.Error(err)
		return
	}
	for i := 0; i < b.N; i++ {
		pdf.ImageByHolder(imgH, 20.0, float64(i)*2.0, nil)
	}

	pdf.SetXY(250, 200)
	pdf.Cell(nil, "gopher and gopher")

	pdf.WritePdf("./test/out/image_bench.pdf")
}

func TestPdfWithImageHolder(t *testing.T) {
	err := initTesting()
	if err != nil {
		t.Error(err)
		return
	}

	pdf := setupDefaultA4PDF(t)
	pdf.AddPage()

	bytesOfImg, err := os.ReadFile("./test/res/PNG_transparency_demonstration_1.png")
	if err != nil {
		t.Error(err)
		return
	}

	imgH, err := ImageHolderByBytes(bytesOfImg)
	if err != nil {
		t.Error(err)
		return
	}

	err = pdf.ImageByHolder(imgH, 20.0, 20, nil)
	if err != nil {
		t.Error(err)
		return
	}

	err = pdf.ImageByHolder(imgH, 20.0, 200, nil)
	if err != nil {
		t.Error(err)
		return
	}

	pdf.SetXY(250, 200)
	pdf.Cell(nil, "gopher and gopher")

	pdf.WritePdf("./test/out/image_test.pdf")
}

func TestPdfWithImageHolderGif(t *testing.T) {
	err := initTesting()
	if err != nil {
		t.Error(err)
		return
	}

	pdf := setupDefaultA4PDF(t)
	pdf.AddPage()

	bytesOfImg, err := os.ReadFile("./test/res/gopher03.gif")
	if err != nil {
		t.Error(err)
		return
	}

	imgH, err := ImageHolderByBytes(bytesOfImg)
	if err != nil {
		t.Error(err)
		return
	}

	err = pdf.ImageByHolder(imgH, 20.0, 20, nil)
	if err != nil {
		t.Error(err)
		return
	}

	err = pdf.ImageByHolder(imgH, 20.0, 200, nil)
	if err != nil {
		t.Error(err)
		return
	}

	pdf.SetXY(250, 200)
	pdf.Cell(nil, "gopher and gopher")

	pdf.WritePdf("./test/out/image_test_gif.pdf")
}

func TestRetrievingNumberOfPdfPage(t *testing.T) {
	pdf := setupDefaultA4PDF(t)
	if pdf.GetNumberOfPages() != 0 {
		t.Error("Invalid starting number of pages, should be 0")
		return
	}
	pdf.AddPage()

	bytesOfImg, err := os.ReadFile("./test/res/gopher01.jpg")
	if err != nil {
		t.Error(err)
		return
	}

	imgH, err := ImageHolderByBytes(bytesOfImg)
	if err != nil {
		t.Error(err)
		return
	}

	err = pdf.ImageByHolder(imgH, 20.0, 20, nil)
	if err != nil {
		t.Error(err)
		return
	}

	if pdf.GetNumberOfPages() != 1 {
		t.Error(err)
		return
	}

	pdf.SetXY(250, 200)
	pdf.Cell(nil, "gopher and gopher")

	pdf.AddPage()

	pdf.SetXY(250, 200)
	pdf.Cell(nil, "gopher and gopher again")

	if pdf.GetNumberOfPages() != 2 {
		t.Error(err)
		return
	}

	pdf.WritePdf("./test/out/number_of_pages_test.pdf")
}

func TestImageCrop(t *testing.T) {
	pdf := setupDefaultA4PDF(t)
	if pdf.GetNumberOfPages() != 0 {
		t.Error("Invalid starting number of pages, should be 0")
		return
	}

	pdf.AddPage()

	bytesOfImg, err := os.ReadFile("./test/res/gopher01.jpg")
	if err != nil {
		t.Error(err)
		return
	}

	imgH, err := ImageHolderByBytes(bytesOfImg)
	if err != nil {
		t.Error(err)
		return
	}

	//err = pdf.ImageByHolder(imgH, 20.0, 20, nil)
	err = pdf.ImageByHolderWithOptions(imgH, ImageOptions{
		//VerticalFlip: true,
		//HorizontalFlip: true,
		Rect: &Rect{
			W: 100,
			H: 100,
		},
		Crop: &CropOptions{
			X:      0,
			Y:      0,
			Width:  10,
			Height: 100,
		},
	})
	if err != nil {
		t.Error(err)
		return
	}

	if pdf.GetNumberOfPages() != 1 {
		t.Error(err)
		return
	}

	pdf.SetXY(250, 200)
	pdf.Cell(nil, "gopher and gopher")

	pdf.AddPage()

	pdf.SetXY(250, 200)
	pdf.Cell(nil, "gopher and gopher again")

	if pdf.GetNumberOfPages() != 2 {
		t.Error(err)
		return
	}

	pdf.WritePdf("./test/out/image_crop.pdf")
}

func BenchmarkAddTTFFontByReader(b *testing.B) {
	ttf, err := os.Open("test/res/LiberationSerif-Regular.ttf")
	if err != nil {
		b.Error(err)
		return
	}
	defer ttf.Close()

	fontData, err := io.ReadAll(ttf)
	if err != nil {
		b.Error(err)
		return
	}

	for n := 0; n < b.N; n++ {
		pdf := &GoPdf{}
		pdf.Start(Config{PageSize: *PageSizeA4})
		if err := pdf.AddTTFFontByReader("LiberationSerif-Regular", bytes.NewReader(fontData)); err != nil {
			return
		}
	}
}

/*
func TestBuffer(t *testing.T) {
	b := bytes.NewReader([]byte("ssssssss"))

	b1, err := ioutil.ReadAll(b)
	if err != nil {
		t.Error(err)
		return
	}
	fmt.Printf("->%s\n", string(b1))
	b.Seek(0, 0)
	b2, err := ioutil.ReadAll(b)
	if err != nil {
		t.Error(err)
		return
	}

	fmt.Printf("+>%s\n", string(b2))
}*/

func BenchmarkAddTTFFontData(b *testing.B) {
	ttf, err := os.Open("test/res/LiberationSerif-Regular.ttf")
	if err != nil {
		b.Error(err)
		return
	}
	defer ttf.Close()

	fontData, err := io.ReadAll(ttf)
	if err != nil {
		b.Error(err)
		return
	}

	for n := 0; n < b.N; n++ {
		pdf := &GoPdf{}
		pdf.Start(Config{PageSize: *PageSizeA4})
		if err := pdf.AddTTFFontData("LiberationSerif-Regular", fontData); err != nil {
			return
		}
	}
}

func TestReuseFontData(t *testing.T) {
	ttf, err := os.Open("test/res/LiberationSerif-Regular.ttf")
	if err != nil {
		t.Error(err)
		return
	}
	defer ttf.Close()

	fontData, err := io.ReadAll(ttf)
	if err != nil {
		t.Error(err)
		return
	}

	pdf1 := &GoPdf{}
	rst1, err := generatePDFBytesByAddTTFFontData(pdf1, fontData)
	if err != nil {
		t.Error(err)
		return
	}

	// Reuse the parsed font data.
	pdf2 := &GoPdf{}
	rst2, err := generatePDFBytesByAddTTFFontData(pdf2, fontData)
	if err != nil {
		t.Error(err)
		return
	}

	if bytes.Compare(rst1, rst2) != 0 {
		t.Error(errors.New("The generated files must be exactly the same."))
		return
	}

	if err := writeFile("./test/out/result1_by_parsed_ttf_font.pdf", rst1, 0644); err != nil {
		t.Error(err)
		return
	}
	if err := writeFile("./test/out/result2_by_parsed_ttf_font.pdf", rst1, 0644); err != nil {
		t.Error(err)
		return
	}
}

func writeFile(name string, data []byte, perm os.FileMode) error {
	if err := initTesting(); err != nil {
		return err
	}
	f, err := os.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, perm)
	if err != nil {
		return err
	}
	_, err = f.Write(data)
	if err1 := f.Close(); err1 != nil && err == nil {
		err = err1
	}
	return err
}

func generatePDFBytesByAddTTFFontData(pdf *GoPdf, fontData []byte) ([]byte, error) {
	pdf.Start(Config{PageSize: *PageSizeA4})
	if pdf.GetNumberOfPages() != 0 {
		return nil, errors.New("Invalid starting number of pages, should be 0")
	}

	if err := pdf.AddTTFFontData("LiberationSerif-Regular", fontData); err != nil {
		return nil, err
	}

	if err := pdf.SetFont("LiberationSerif-Regular", "", 14); err != nil {
		return nil, err
	}

	pdf.AddPage()
	if err := pdf.Text("Test PDF content."); err != nil {
		return nil, err
	}

	return pdf.GetBytesPdfReturnErr()
}

func TestWhiteTransparent(t *testing.T) {
	err := initTesting()
	if err != nil {
		t.Error(err)
		return
	}
	// create pdf.
	pdf := GoPdf{}
	pdf.Start(Config{PageSize: *PageSizeA4})
	pdf.AddPage()

	var glyphNotFoundOfLiberationSerif []rune
	err = pdf.AddTTFFontWithOption("LiberationSerif-Regular", "test/res/LiberationSerif-Regular.ttf", TtfOption{
		OnGlyphNotFound: func(r rune) { //call when can not find glyph inside ttf file.
			glyphNotFoundOfLiberationSerif = append(glyphNotFoundOfLiberationSerif, r)
			//log.Printf("glyph not found %c", r)
		},
	})
	if err != nil {
		t.Error(err)
		return
	}
	err = pdf.SetFont("LiberationSerif-Regular", "", 14)
	if err != nil {
		t.Error(err)
		return
	}
	// write text.
	op := CellOption{Align: Left | Middle}
	rect := Rect{W: 20, H: 30}
	pdf.SetXY(350, 50)
	err = pdf.Cell(&rect, "あい")
	//err = pdf.CellWithOption(&rect, "あい", op)
	//err = pdf.CellWithOption(&rect, "あ", op)
	//err = pdf.CellWithOption(&rect, "a", op)
	if err != nil {
		t.Error(err)
		return
	}
	pdf.SetY(100)
	err = pdf.CellWithOption(&rect, "abcdef.", op)
	if err != nil {
		t.Error(err)
		return
	}

	//coz あ and い  not contain in "test/res/LiberationSerif-Regular.ttf"
	if len(glyphNotFoundOfLiberationSerif) != 2 {
		t.Error(err)
		return
	}

	//pdf.SetNoCompression()
	err = pdf.WritePdf("./test/out/white_transparent.pdf")
	if err != nil {
		t.Error(err)
		return
	}

}

func TestRectangle(t *testing.T) {
	err := initTesting()
	if err != nil {
		t.Error(err)
		return
	}
	// create pdf.
	pdf := GoPdf{}
	pdf.Start(Config{PageSize: *PageSizeA4})
	pdf.AddPage()

	pdf.SetStrokeColor(240, 98, 146)
	pdf.SetLineWidth(1)
	pdf.SetFillColor(255, 255, 255)
	// draw rectangle with round radius
	err = pdf.Rectangle(100.6, 150.8, 150.3, 379.3, "DF", 20, 10)
	if err != nil {
		t.Error(err)
		return
	}

	// draw rectangle with round radius but less point number
	err = pdf.Rectangle(200.6, 150.8, 250.3, 379.3, "DF", 20, 2)
	if err != nil {
		t.Error(err)
		return
	}

	pdf.SetStrokeColor(240, 98, 146)
	pdf.SetLineWidth(1)
	pdf.SetFillColor(255, 255, 255)
	// draw rectangle directly
	err = pdf.Rectangle(100.6, 50.8, 130, 150, "DF", 0, 0)
	if err != nil {
		t.Error(err)
		return
	}

	err = pdf.WritePdf("./test/out/rectangle_with_round_corner.pdf")
	if err != nil {
		t.Error(err)
		return
	}
}

func TestWhiteTransparent195(t *testing.T) {
	err := initTesting()
	if err != nil {
		t.Error(err)
		return
	}
	// create pdf.
	pdf := GoPdf{}
	pdf.Start(Config{PageSize: *PageSizeA4})
	pdf.AddPage()

	var glyphNotFoundOfLiberationSerif []rune
	//err = pdf.AddTTFFontWithOption("LiberationSerif-Regular", "/Users/oneplus/Code/Work/gopdf_old/test/res/Meera-Regular.ttf", TtfOption{
	err = pdf.AddTTFFontWithOption("LiberationSerif-Regular", "test/res/LiberationSerif-Regular.ttf", TtfOption{
		OnGlyphNotFound: func(r rune) { //call when can not find glyph inside ttf file.
			glyphNotFoundOfLiberationSerif = append(glyphNotFoundOfLiberationSerif, r)
		},
		OnGlyphNotFoundSubstitute: func(r rune) rune {
			//return r
			return rune('\u20b0') //(U+25A1) = “□”
		},
	})
	if err != nil {
		t.Error(err)
		return
	}
	err = pdf.SetFont("LiberationSerif-Regular", "", 14)
	if err != nil {
		t.Error(err)
		return
	}
	// write text.
	op := CellOption{Align: Left | Middle}
	rect := Rect{W: 20, H: 30}
	pdf.SetXY(350, 50)
	//err = pdf.Cell(&rect, "あいうえ") // OK.
	//err = pdf.Cell(&rect, "あうう") // OK.
	err = pdf.CellWithOption(&rect, "あいうえ", op) // NG. "abcdef." is White/Transparent.
	//err = pdf.Cell(&rect, " あいうえ") // NG. "abcdef." is White/Transparent.
	// err = pdf.Cell(&rect, "あいうえ ") // NG. "abcdef." is White/Transparent.
	if err != nil {
		t.Error(err)
		return
	}
	pdf.SetY(100)
	err = pdf.CellWithOption(&rect, "abcกdef.", op)
	if err != nil {
		t.Error(err)
		return
	}

	//coz あ い う え  not contain in "test/res/LiberationSerif-Regular.ttf"
	// if len(glyphNotFoundOfLiberationSerif) != 4 {
	// 	t.Error(err)
	// 	return
	// }

	pdf.SetNoCompression()
	err = pdf.WritePdf("./test/out/white_transparent195.pdf")
	if err != nil {
		t.Error(err)
		return
	}
}

func TestClearValue(t *testing.T) {
	err := initTesting()
	if err != nil {
		t.Error(err)
		return
	}

	pdf := GoPdf{}
	pdf.Start(Config{PageSize: *PageSizeA4, Protection: PDFProtectionConfig{
		UseProtection: true,
		OwnerPass:     []byte("123456"),
		UserPass:      []byte("123456"),
	}})
	pdf.AddPage()
	err = pdf.AddTTFFont("LiberationSerif-Regular", "./test/res/LiberationSerif-Regular.ttf")
	if err != nil {
		t.Error(err)
		return
	}

	err = pdf.SetFont("LiberationSerif-Regular", "", 14)
	if err != nil {
		log.Print(err.Error())
		return
	}

	bytesOfImg, err := os.ReadFile("./test/res/PNG_transparency_demonstration_1.png")
	if err != nil {
		t.Error(err)
		return
	}

	imgH, err := ImageHolderByBytes(bytesOfImg)
	if err != nil {
		t.Error(err)
		return
	}

	err = pdf.ImageByHolder(imgH, 20.0, 20, nil)
	if err != nil {
		t.Error(err)
		return
	}

	pdf.SetXY(250, 200)
	pdf.Cell(nil, "gopher and gopher")
	pdf.SetInfo(PdfInfo{
		Title: "xx",
	})
	pdf.WritePdf("./test/out/test_clear_value.pdf")

	//reset
	pdf.Start(Config{PageSize: *PageSizeA4})

	pdf2 := GoPdf{}
	pdf2.Start(Config{PageSize: *PageSizeA4})

	//check
	if pdf.margins != pdf2.margins {
		t.Fatal("pdf.margins != pdf2.margins")
	}

	if len(pdf2.pdfObjs) != len(pdf.pdfObjs) {
		t.Fatalf("len(pdf2.pdfObjs) != len(pdf.pdfObjs)")
	}

	if len(pdf.anchors) > 0 {
		t.Fatalf("len( pdf.anchors) = %d", len(pdf.anchors))
	}

	if len(pdf.indexEncodingObjFonts) != len(pdf2.indexEncodingObjFonts) {
		t.Fatalf("len(pdf.indexEncodingObjFonts) != len(pdf2.indexEncodingObjFonts)")
	}

	if pdf.indexOfContent != pdf2.indexOfContent {
		t.Fatalf("pdf.indexOfContent != pdf2.indexOfContent")
	}

	if pdf.buf.Len() > 0 {
		t.Fatalf("pdf.buf.Len() > 0")
	}

	if pdf.pdfProtection != nil {
		t.Fatalf("pdf.pdfProtection is not nil")
	}
	if pdf.encryptionObjID != 0 {
		t.Fatalf("encryptionObjID %d", pdf.encryptionObjID)
	}

	if pdf.info != nil {
		t.Fatalf("pdf.info %v", pdf.info)
	}
	if pdf.infoObjID != 0 {
		t.Fatalf("infoObjID %d", pdf.infoObjID)
	}
}

func TestMultiCellLastRuneWraps(t *testing.T) {
	pdf := setupDefaultA4PDF(t)
	pdf.AddPage()
	width, err := pdf.MeasureTextWidth("W")
	if err != nil {
		t.Fatal(err)
	}
	_, height, err := pdf.IsFitMultiCell(&Rect{W: width, H: 100}, "W")
	if err != nil || height <= 0 {
		t.Fatalf("measuring one line: height %v, err %v", height, err)
	}

	for _, lines := range []float64{1, 2} {
		pdf.SetXY(20, 0)
		rect := &Rect{W: width, H: lines * height}
		if err := pdf.MultiCell(rect, "WW"); err != nil {
			t.Fatal(err)
		}
		if got := pdf.GetY(); got != rect.H {
			t.Errorf("room for %v line(s): cursor at %v, want %v", lines, got, rect.H)
		}
	}
}

func TestMultiCellFloatRight(t *testing.T) {
	pdf := setupDefaultA4PDF(t)
	pdf.AddPage()
	rect := &Rect{W: 90, H: 50}
	for _, float := range []int{0, Right} {
		pdf.SetXY(40, 60)
		if err := pdf.MultiCellWithOption(rect, "first line\nsecond line", CellOption{Float: float}); err != nil {
			t.Fatal(err)
		}
		x, y := pdf.GetX(), pdf.GetY()
		if float == Right {
			if x != 130 || y != 60 {
				t.Errorf("Float Right: got (%v, %v), want (130, 60)", x, y)
			}
		} else if x != 40 || y <= 60 {
			t.Errorf("default: got (%v, %v), want to continue below at x=40", x, y)
		}
	}
}

func TestSplitTextCRLF(t *testing.T) {
	pdf := setupDefaultA4PDF(t)
	width, err := pdf.MeasureTextWidth("first")
	if err != nil {
		t.Fatal(err)
	}
	for _, opt := range []*BreakOption{nil, {Mode: BreakModeIndicatorSensitive, BreakIndicator: ' '}} {
		lines, err := pdf.SplitTextWithOption("first\r\n\r\nlast", width+0.1, opt)
		if err != nil {
			t.Fatal(err)
		}
		if want := []string{"first", "", "last"}; !reflect.DeepEqual(lines, want) {
			t.Errorf("got %q, want %q", lines, want)
		}
	}
}

func TestSplitTextNarrowerThanOneRune(t *testing.T) {
	pdf := setupDefaultA4PDF(t)
	width, err := pdf.MeasureTextWidth("W")
	if err != nil {
		t.Fatal(err)
	}
	for _, opt := range []*BreakOption{nil, {Mode: BreakModeIndicatorSensitive, BreakIndicator: ' '}} {
		lines, err := pdf.SplitTextWithOption("WW", width/2, opt)
		if err != nil {
			t.Fatal(err)
		}
		if len(lines) != 2 || lines[0] != "W" || lines[1] != "W" {
			t.Errorf("expected one W per line, got %q", lines)
		}
	}
}

func TestSplitTextSeparatorDoesNotFit(t *testing.T) {
	pdf := setupDefaultA4PDF(t)
	tests := []struct {
		name  string
		in    string
		width string // the line is just wide enough for this text
		want  []string
	}{
		{"on any line", "ab", "a", []string{"a", "b"}},
		{"after more than the first rune", "abc", "a-", []string{"a", "b", "c"}},
		{"on a later line", "iiiWW", "W", []string{"i-", "i-", "i", "W", "W"}},
		{"after a new line", "iii\nWW", "W", []string{"iii", "W", "W"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			width, err := pdf.MeasureTextWidth(tt.width)
			if err != nil {
				t.Fatal(err)
			}
			got, err := pdf.SplitTextWithOption(tt.in, width+0.1, &BreakOption{Mode: BreakModeStrict, Separator: "-"})
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestSplitTextWithOptions(t *testing.T) {
	err := initTesting()
	if err != nil {
		t.Error(err)
		return
	}

	pdf := setupDefaultA4PDF(t)

	var splitTextTests = []struct {
		name string
		in   string
		opts *BreakOption
		exp  []string
	}{
		{
			"strict breaks no separator",
			"Lorem ipsum dolor sit amet, consetetur",
			&DefaultBreakOption,
			[]string{"Lorem ipsum dol", "or sit amet, conse", "tetur"},
		},
		{
			"no options given",
			"Lorem ipsum dolor sit amet, consetetur",
			nil,
			[]string{"Lorem ipsum dol", "or sit amet, conse", "tetur"},
		},
		{
			"strict breaks with separator",
			"Lorem ipsum dolor sit amet, consetetur",
			&BreakOption{
				Separator: "-",
				Mode:      BreakModeStrict,
			},
			[]string{"Lorem ipsum d-", "olor sit amet, c-", "onsetetur"},
		},
		{
			"text with possible word-wrap",
			"Lorem ipsum dolor sit amet, consetetur",
			&BreakOption{
				BreakIndicator: ' ',
				Mode:           BreakModeIndicatorSensitive,
			},
			[]string{"Lorem ipsum", "dolor sit amet,", "consetetur"},
		},
		{
			"text without possible word-wrap",
			"Loremipsumdolorsitamet,consetetur",
			&BreakOption{
				BreakIndicator: ' ',
				Mode:           BreakModeIndicatorSensitive,
			},
			[]string{"Loremipsumdolo", "rsitamet,consetet", "ur"},
		},
		{
			"text with only empty spaces",
			"                                                ",
			&BreakOption{
				BreakIndicator: ' ',
				Mode:           BreakModeIndicatorSensitive,
			},
			[]string{"                           ", "                    "},
		},
	}

	for _, tt := range splitTextTests {
		t.Run(tt.name, func(t *testing.T) {
			lines, err := pdf.SplitTextWithOption(tt.in, 100, tt.opts)
			if err != nil {
				t.Fatal(err)
			}
			if len(lines) != len(tt.exp) {
				t.Fatalf("amount of expected and split lines invalid. Expected: %d, result: %d", len(tt.exp), len(lines))
			}
			for i, e := range tt.exp {
				if e != lines[i] {
					t.Fatalf("split text invalid. Expected: '%s', result: '%s'", e, lines[i])
				}
			}
		})
	}
}

func TestTextColor(t *testing.T) {
	err := initTesting()
	if err != nil {
		t.Error(err)
		return
	}

	// create pdf.
	pdf := GoPdf{}
	pdf.Start(Config{PageSize: *PageSizeA4})
	pdf.AddPage()
	err = pdf.AddTTFFont("LiberationSerif", "./test/res/LiberationSerif-Regular.ttf")
	if err != nil {
		t.Error(err)
		return
	}

	err = pdf.SetFont("LiberationSerif", "", 14)
	if err != nil {
		t.Error(err)
		return
	}

	pdf.SetTextColor(255, 0, 2)
	pdf.Br(20)
	pdf.Cell(nil, "a")

	pdf.SetTextColorCMYK(0, 6, 14, 0)
	pdf.Br(20)
	pdf.Cell(nil, "b")

	err = pdf.WritePdf("./test/out/colored_text.pdf")
	if err != nil {
		t.Error(err)
		return
	}
}

func TestAddHeaderFooter(t *testing.T) {
	err := initTesting()
	if err != nil {
		t.Error(err)
		return
	}

	// create pdf.
	pdf := GoPdf{}
	pdf.Start(Config{PageSize: *PageSizeA4})

	err = pdf.AddTTFFont("LiberationSerif-Regular", "./test/res/LiberationSerif-Regular.ttf")
	if err != nil {
		t.Error(err)
		return
	}

	err = pdf.SetFont("LiberationSerif-Regular", "", 14)
	if err != nil {
		log.Print(err.Error())
		return
	}

	pdf.AddHeader(func() {
		pdf.SetY(5)
		pdf.Cell(nil, "header")
	})
	pdf.AddFooter(func() {
		pdf.SetY(825)
		pdf.Cell(nil, "footer")
	})

	pdf.AddPage()
	pdf.SetY(400)
	pdf.Text("page 1 content")
	pdf.AddPage()
	pdf.SetY(400)
	pdf.Text("page 2 content")

	err = pdf.WritePdf("./test/out/header_footer.pdf")
	if err != nil {
		t.Error(err)
		return
	}
}

// TestPdfBinaryHeader verifies that the compiled PDF starts with the correct
// "%PDF-1.7" version header followed by the 4-byte binary marker
// (0xE2 0xE3 0xCF 0xD3). Per the PDF spec, this binary marker must contain
// at least four bytes >= 128 so that file-transfer tools treat the file as
// binary instead of text.
func TestPdfBinaryHeader(t *testing.T) {
	if err := initTesting(); err != nil {
		t.Fatal(err)
	}

	pdf := GoPdf{}
	pdf.Start(Config{PageSize: *PageSizeA4})
	pdf.AddPage()

	got, err := pdf.GetBytesPdfReturnErr()
	if err != nil {
		t.Fatalf("GetBytesPdfReturnErr() error = %v", err)
	}

	want := []byte("%PDF-1.7\n%\xe2\xe3\xcf\xd3\n\n")
	if len(got) < len(want) {
		t.Fatalf("compiled pdf too short: got %d bytes, want at least %d", len(got), len(want))
	}
	if !bytes.Equal(got[:len(want)], want) {
		t.Fatalf("pdf header mismatch:\n got: % x\nwant: % x", got[:len(want)], want)
	}

	binaryMarker := got[10:14]
	expectedMarker := []byte{0xE2, 0xE3, 0xCF, 0xD3}
	if !bytes.Equal(binaryMarker, expectedMarker) {
		t.Fatalf("binary marker mismatch:\n got: % x\nwant: % x", binaryMarker, expectedMarker)
	}
	for i, b := range binaryMarker {
		if b < 128 {
			t.Fatalf("binary marker byte %d (0x%02x) must be >= 128 to satisfy PDF spec", i, b)
		}
	}
}

func initTesting() error {
	err := os.MkdirAll("./test/out", 0777)
	if err != nil {
		return err
	}
	return nil
}

// setupDefaultA4PDF creates an A4 sized pdf with a plain configuration adding and setting the required fonts for
// further processing. Tests will fail in case adding or setting the font fails.
func setupDefaultA4PDF(t *testing.T) *GoPdf {
	pdf := GoPdf{}
	pdf.Start(Config{PageSize: *PageSizeA4})
	err := pdf.AddTTFFont("LiberationSerif-Regular", "./test/res/LiberationSerif-Regular.ttf")
	if err != nil {
		t.Fatal(err)
	}

	err = pdf.SetFont("LiberationSerif-Regular", "", 14)
	if err != nil {
		log.Fatal(err)
	}
	return &pdf
}

func TestImportPagesFromSourceKeepsPageSize(t *testing.T) {
	for _, tc := range []struct {
		name   string
		config Config
	}{
		{"points", Config{PageSize: Rect{W: 72, H: 144}}},
		{"millimeters", Config{Unit: UnitMM, PageSize: Rect{W: 25.4, H: 50.8}}},
		{"custom unit", Config{ConversionForUnit: 2, PageSize: Rect{W: 36, H: 72}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var merged GoPdf
			merged.Start(tc.config)
			merged.SetCompressLevel(0)
			sizes := []Rect{{W: 300, H: 500}, {W: 600, H: 400}}
			for _, size := range sizes {
				var src GoPdf
				src.Start(Config{PageSize: size})
				src.AddPage()
				src.Line(10, 10, size.W-10, size.H-10)
				b, err := src.GetBytesPdfReturnErr()
				if err != nil {
					t.Fatal(err)
				}
				if err := merged.ImportPagesFromSource(b, "/MediaBox"); err != nil {
					t.Fatal(err)
				}
			}
			merged.AddPage()
			merged.Line(0, 0, 1, 1)
			out, err := merged.GetBytesPdfReturnErr()
			if err != nil {
				t.Fatal(err)
			}
			r := io.ReadSeeker(bytes.NewReader(out))
			pages := merged.GetStreamPageSizes(&r)
			for i, want := range append(sizes, Rect{W: 72, H: 144}) {
				box := pages[i+1]["/MediaBox"]
				if box["w"] != want.W || box["h"] != want.H {
					t.Errorf("page %d size = %v x %v, want %v x %v", i+1, box["w"], box["h"], want.W, want.H)
				}
			}
			// Both forms should be painted at their native size at the page origin.
			if n := bytes.Count(out, []byte("1.0000 0 0 1.0000 0.0000 0.0000 cm /GOFPDITPL")); n != len(sizes) {
				t.Errorf("got %d unscaled, untranslated forms, want %d", n, len(sizes))
			}
		})
	}
}

func TestImportPagesFromSourceMissingBox(t *testing.T) {
	var src, dst GoPdf
	src.Start(Config{PageSize: *PageSizeA4})
	src.AddPage()
	src.Line(1, 1, 2, 2)
	b, err := src.GetBytesPdfReturnErr()
	if err != nil {
		t.Fatal(err)
	}
	dst.Start(Config{PageSize: *PageSizeA4})
	if err := dst.ImportPagesFromSource(b, "/TrimBox"); err == nil {
		t.Fatal("expected an error for an absent TrimBox")
	}
}

// importTestPDF returns a PDF with one page for each width. The page draws a
// vertical line at x = width, so its content identifies it as well as its size.
func importTestPDF(t *testing.T, widths ...float64) []byte {
	t.Helper()
	var src GoPdf
	src.Start(Config{PageSize: *PageSizeA4})
	for _, w := range widths {
		src.AddPageWithOption(PageOption{PageSize: &Rect{W: w, H: 100}})
		src.Line(w, 0, w, 50)
	}
	b, err := src.GetBytesPdfReturnErr()
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// drawStreamPage imports and draws a page, and returns the name of its template.
func drawStreamPage(pdf *GoPdf, rs *io.ReadSeeker, page int) string {
	pdf.UseImportedTemplate(pdf.ImportPageStream(rs, page, "/MediaBox"), 0, 0, 100, 100)
	return drawnTemplate(pdf)
}

// drawnTemplate returns the name of the template that was drawn last.
func drawnTemplate(pdf *GoPdf) string {
	return pdf.getContent().listCache.last().(*cacheContentImportedTemplate).tplName
}

// templateLineX returns the x of the line in a page imported from importTestPDF.
func templateLineX(t *testing.T, pdf *GoPdf, name string) float64 {
	t.Helper()
	id, ok := pdf.pdfObjs[pdf.indexOfProcSet].(*ProcSetObj).ImportedTemplateIds[name]
	if !ok {
		t.Fatalf("template %s was not imported", name)
	}
	data := pdf.pdfObjs[id-1].(*ImportedObj).Data
	zr, err := zlib.NewReader(strings.NewReader(data[strings.Index(data, "stream\n")+len("stream\n"):]))
	if err != nil {
		t.Fatal(err)
	}
	content, err := io.ReadAll(zr)
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`([0-9.]+) [0-9.]+ m `).FindSubmatch(content)
	if m == nil {
		t.Fatalf("no line in template %s: %q", name, content)
	}
	x, err := strconv.ParseFloat(string(m[1]), 64)
	if err != nil {
		t.Fatal(err)
	}
	return x
}

func TestImportPageStreamReusedVariable(t *testing.T) {
	var pdf GoPdf
	pdf.Start(Config{PageSize: *PageSizeA4})
	pdf.AddPage()

	var rs io.ReadSeeker
	for _, want := range []float64{100, 200, 300} {
		rs = bytes.NewReader(importTestPDF(t, want))
		if got := pdf.GetStreamPageSizes(&rs)[1]["/MediaBox"]["w"]; got != want {
			t.Errorf("page width = %v, want %v", got, want)
		}
		if got := templateLineX(t, &pdf, drawStreamPage(&pdf, &rs, 1)); got != want {
			t.Errorf("imported the page with its line at %v, want %v", got, want)
		}
	}
}

func TestImportPagesFromSourceReusedVariable(t *testing.T) {
	var pdf GoPdf
	pdf.Start(Config{PageSize: *PageSizeA4})

	var rs io.ReadSeeker
	for _, want := range []float64{100, 200, 300} {
		rs = bytes.NewReader(importTestPDF(t, want))
		if err := pdf.ImportPagesFromSource(&rs, "/MediaBox"); err != nil {
			t.Fatal(err)
		}
		if got := templateLineX(t, &pdf, drawnTemplate(&pdf)); got != want {
			t.Errorf("imported the page with its line at %v, want %v", got, want)
		}
	}
}

func TestImportPageStreamAlternatingReaders(t *testing.T) {
	a := io.ReadSeeker(bytes.NewReader(importTestPDF(t, 101, 102, 103)))
	b := io.ReadSeeker(bytes.NewReader(importTestPDF(t, 201, 202, 203)))

	t.Run("one variable", func(t *testing.T) {
		var pdf GoPdf
		pdf.Start(Config{PageSize: *PageSizeA4})
		pdf.AddPage()
		var rs io.ReadSeeker
		var tpls []string
		for page := 1; page <= 3; page++ {
			for _, rs = range []io.ReadSeeker{a, b} {
				tpls = append(tpls, drawStreamPage(&pdf, &rs, page))
			}
		}
		for i, want := range []float64{101, 201, 102, 202, 103, 203} {
			if got := templateLineX(t, &pdf, tpls[i]); got != want {
				t.Errorf("import %d has its line at %v, want %v", i, got, want)
			}
		}
	})

	t.Run("two variables", func(t *testing.T) {
		var pdf GoPdf
		pdf.Start(Config{PageSize: *PageSizeA4})
		pdf.AddPage()
		parsed := map[*io.ReadSeeker]*gofpdi.PdfReader{}
		for page := 1; page <= 3; page++ {
			for i, rs := range []*io.ReadSeeker{&a, &b} {
				want := float64(100*(i+1) + page)
				if got := pdf.GetStreamPageSizes(rs)[page]["/MediaBox"]["w"]; got != want {
					t.Errorf("page width = %v, want %v", got, want)
				}
				if page == 1 {
					parsed[rs] = pdf.fpdi.GetReader()
				} else if pdf.fpdi.GetReader() != parsed[rs] {
					t.Errorf("stream %d was parsed again for page %d", i, page)
				}
			}
		}
	})
}

func TestImportStreamAfterReaderReset(t *testing.T) {
	var pdf GoPdf
	pdf.Start(Config{PageSize: *PageSizeA4})
	pdf.AddPage()

	r := bytes.NewReader(nil)
	for _, want := range []float64{100, 200, 300} {
		r.Reset(importTestPDF(t, want))
		if err := pdf.ImportPagesFromSource(r, "/MediaBox"); err != nil {
			t.Fatal(err)
		}
		if got := templateLineX(t, &pdf, drawnTemplate(&pdf)); got != want {
			t.Errorf("ImportPagesFromSource imported the page with its line at %v, want %v", got, want)
		}
		rs := io.ReadSeeker(r)
		if got := templateLineX(t, &pdf, drawStreamPage(&pdf, &rs, 1)); got != want {
			t.Errorf("ImportPageStream imported the page with its line at %v, want %v", got, want)
		}
	}
}

// uncomparableReader is a reader whose type can't be compared.
type uncomparableReader struct {
	*bytes.Reader
	_ []byte
}

func TestImportPageStreamUncomparableReader(t *testing.T) {
	var pdf GoPdf
	pdf.Start(Config{PageSize: *PageSizeA4})
	pdf.AddPage()

	var rs io.ReadSeeker
	for _, want := range []float64{100, 200, 300} {
		rs = uncomparableReader{Reader: bytes.NewReader(importTestPDF(t, want))}
		if got := templateLineX(t, &pdf, drawStreamPage(&pdf, &rs, 1)); got != want {
			t.Errorf("imported the page with its line at %v, want %v", got, want)
		}
	}
}

func TestImportStreamsWithGC(t *testing.T) {
	srcs := make([][]byte, 50)
	for i := range srcs {
		srcs[i] = importTestPDF(t, float64(100+i))
	}

	t.Run("one document", func(t *testing.T) {
		var pdf GoPdf
		pdf.Start(Config{PageSize: *PageSizeA4})
		for i, b := range srcs {
			var src interface{} = b
			if i%2 == 1 {
				src = bytes.NewReader(b)
			}
			if err := pdf.ImportPagesFromSource(src, "/MediaBox"); err != nil {
				t.Fatal(err)
			}
			if got, want := templateLineX(t, &pdf, drawnTemplate(&pdf)), float64(100+i); got != want {
				t.Fatalf("source %d: imported the page with its line at %v, want %v", i, got, want)
			}
			runtime.GC()
		}
	})

	// The importer outlives the documents here.
	t.Run("shared importer", func(t *testing.T) {
		importer := gofpdi.NewImporter()
		for i, src := range srcs {
			var pdf GoPdf
			pdf.StartWithImporter(Config{PageSize: *PageSizeA4}, importer)
			pdf.AddPage()
			rs := io.ReadSeeker(bytes.NewReader(src))
			if got, want := templateLineX(t, &pdf, drawStreamPage(&pdf, &rs, 1)), float64(100+i); got != want {
				t.Fatalf("source %d: imported the page with its line at %v, want %v", i, got, want)
			}
			runtime.GC()
		}
	})
}

func TestImportPagesFromFile(t *testing.T) {
	err := os.MkdirAll("./test/out", 0777)
	if err != nil {
		t.Error(err)
		return
	}

	pdf := GoPdf{}
	pdf.Start(Config{PageSize: *PageSizeA4})

	err = pdf.ImportPagesFromSource("./examples/outline_example/outline_demo.pdf", "/MediaBox")
	if err != nil {
		t.Error(err)
		return
	}

	err = pdf.AddTTFFont("LiberationSerif-Regular", "./test/res/LiberationSerif-Regular.ttf")
	if err != nil {
		t.Error(err)
		return
	}
	err = pdf.SetFont("LiberationSerif-Regular", "", 14)

	err = pdf.SetPage(1)
	if err != nil {
		t.Error(err)
		return
	}
	pdf.SetXY(350, 50)
	err = pdf.Cell(&Rect{W: 20, H: 30}, "Hello World")
	if err != nil {
		t.Error(err)
		return
	}
	err = pdf.SetPage(2)
	if err != nil {
		t.Error(err)
		return
	}
	pdf.SetXY(350, 50)
	err = pdf.Cell(&Rect{W: 20, H: 30}, "Hello World")
	if err != nil {
		t.Error(err)
		return
	}
	err = pdf.SetPage(3)
	if err != nil {
		t.Error(err)
		return
	}
	pdf.SetXY(350, 50)
	err = pdf.Cell(&Rect{W: 20, H: 30}, "Hello World")
	if err != nil {
		t.Error(err)
		return
	}

	err = pdf.WritePdf("./test/out/open-existing-pdf.pdf")
	if err != nil {
		t.Error(err)
		return
	}
}
