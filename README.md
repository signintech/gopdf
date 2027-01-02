# gopdf

[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT) [![Supported by Tidelift](https://tidelift.com/badges/package/go/github.com/signintech/gopdf)](https://tidelift.com/subscription/pkg/go-github.com-signintech-gopdf?utm_source=go-github.com-signintech-gopdf&utm_medium=referral&utm_campaign=readme) [![OpenSSF Best Practices](https://www.bestpractices.dev/projects/17190/badge)](https://www.bestpractices.dev/projects/17190)

gopdf is a simple library for generating PDF document written in Go.

A minimum version of Go 1.13 is required.

<sub><em>If gopdf made your day a little easier, feel free to [support the project](#support-gopdf).</em></sub>

## Features

- Unicode subfont embedding. (Chinese, Japanese, Korean, etc.)
- Draw line, oval, rect, curve
- Draw image ( jpg, png )
  - Set image mask
- Password protection
- Font [kerning](https://en.wikipedia.org/wiki/Kerning)
- Text alignment (left, center, right, justify)

## Installation

```
go get -u github.com/signintech/gopdf
```

### Print text

Run the examples that use files under `test/res` from the repository root.

```go

package main
import (
	"log"
	"github.com/signintech/gopdf"
)

func main() {

	pdf := gopdf.GoPdf{}
	pdf.Start(gopdf.Config{ PageSize: *gopdf.PageSizeA4 })
	pdf.AddPage()
	err := pdf.AddTTFFont("serif", "test/res/LiberationSerif-Regular.ttf")
	if err != nil {
		log.Print(err.Error())
		return
	}

	err = pdf.SetFont("serif", "", 14)
	if err != nil {
		log.Print(err.Error())
		return
	}
	pdf.Cell(nil, "Hello")
	pdf.WritePdf("hello.pdf")

}

```

### Check whether a font is registered

Use `pdf.IsFontAdded("serif", "B")` or `pdf.IsFontAddedWithStyle("serif", gopdf.Bold)`
to check for a bold face without changing the current font. Bold and italic
faces must be registered separately. Underline, superscript and subscript are
decorations, so adding a font with any of them still registers the underlying
face. Only the decorations requested when selecting the font are applied.

### Justified text

Use `Justify` in `CellOption.Align` to stretch text to the full cell width.
It works for a single line (`CellWithOption`) and for wrapped paragraphs
(`MultiCellWithOption`). In a paragraph, every line is justified except the
last line, which stays left-aligned. A line with no spaces, or one that already
fills (or overflows) the cell, is left-aligned unchanged.

```go
// Single justified line
pdf.CellWithOption(&gopdf.Rect{W: 400, H: 20}, text,
    gopdf.CellOption{Align: gopdf.Justify | gopdf.Top})

// Justified paragraph (last line left-aligned automatically)
pdf.MultiCellWithOption(&gopdf.Rect{W: 400, H: 200}, paragraph,
    gopdf.CellOption{Align: gopdf.Justify})
```

### Superscript and subscript

Set `gopdf.Superscript` or `gopdf.Subscript` with `SetFontWithStyle` and the
glyph size and baseline shift are derived from the font's own metrics (with
sensible fallbacks). The logical font size keeps governing line layout, so
script runs share the baseline of the surrounding text.

```go
pdf.SetFont("font", "", 14)
pdf.Cell(nil, "E = mc")
pdf.SetFontWithStyle("font", gopdf.Superscript, 14)
pdf.Cell(nil, "2")
pdf.SetFontWithStyle("font", gopdf.Regular, 14)
pdf.Cell(nil, ", said Einstein")
```

### Set text color using RGB color model

```go
pdf.SetTextColor(156, 197, 140)
pdf.Cell(nil, "Hello")
```

### Set text color using CMYK color model

```go
pdf.SetTextColorCMYK(0, 6, 14, 0)
pdf.Cell(nil, "Hello")
```

### Image

```go

package main
import (
	"log"
	"github.com/signintech/gopdf"
)

func main() {
	pdf := gopdf.GoPdf{}
	pdf.Start(gopdf.Config{PageSize: *gopdf.PageSizeA4 })
	pdf.AddPage()
	var err error
	err = pdf.AddTTFFont("serif", "test/res/LiberationSerif-Regular.ttf")
	if err != nil {
		log.Print(err.Error())
		return
	}

	if err := pdf.Image("test/res/gopher01.jpg", 200, 50, nil); err != nil {
		log.Print(err.Error())
		return
	}
	err = pdf.SetFont("serif", "", 14)
	if err != nil {
		log.Print(err.Error())
		return
	}
	pdf.SetXY(250, 200) //move current location
	pdf.Cell(nil, "gopher and gopher") //print text

	pdf.WritePdf("image.pdf")
}
```

#### PNG memory limit

When using PNG images with transparency (alpha), gopdf limits the unpacked image size to **512 MiB** by default (about `11,585 x 11,585 px` for RGBA) to protect against PNG files that use too much memory.

You can change this limit in `Config.Image.MaxPngDecompressedSize` (if `0` or less, the default `512 MiB` is used):

```go
pdf.Start(gopdf.Config{
	PageSize: *gopdf.PageSizeA4,
	Image: gopdf.ImageConfig{
		MaxPngDecompressedSize: 128 * 1024 * 1024, // 128 MiB (~5,792 x 5,792 px RGBA)
	},
})
```

### Links

```go

package main

import (
	"log"
	"github.com/signintech/gopdf"
)

func main()  {
	pdf := gopdf.GoPdf{}
	pdf.Start(gopdf.Config{ PageSize: *gopdf.PageSizeA4 })
	pdf.AddPage()
	err := pdf.AddTTFFont("serif", "test/res/LiberationSerif-Regular.ttf")
	if err != nil {
		log.Print(err.Error())
		return
	}

	err = pdf.SetFont("serif", "", 14)
	if err != nil {
		log.Print(err.Error())
		return
	}

	pdf.SetXY(30, 40)
	pdf.Text("Link to example.com")
	pdf.AddExternalLink("http://example.com/", 27.5, 28, 125, 15)

	pdf.SetXY(30, 70)
	pdf.Text("Link to second page")
	pdf.AddInternalLink("anchor", 27.5, 58, 120, 15)

	pdf.AddPage()
	pdf.SetXY(30, 100)
	pdf.SetAnchor("anchor")
	pdf.Text("Anchor position")

	pdf.WritePdf("hello.tmp.pdf")

}
```

### Header and Footer

```go

package main

import (
    "log"
    "github.com/signintech/gopdf"
)

func main() {
    pdf := gopdf.GoPdf{}
    pdf.Start(gopdf.Config{ PageSize: *gopdf.PageSizeA4 })

    err := pdf.AddTTFFont("font1", "test/res/LiberationSerif-Regular.ttf")
    if err != nil {
        log.Print(err.Error())
        return
    }

    err = pdf.SetFont("font1", "", 14)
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

    pdf.WritePdf("header-footer.tmp.pdf")

}

```

### Draw line

```go
pdf.SetLineWidth(2)
pdf.SetLineType("dashed")
pdf.Line(10, 30, 585, 30)
```

### Draw oval

```go
pdf.SetLineWidth(1)
pdf.Oval(100, 200, 500, 500)
```

### Draw polygon

```go
pdf.SetStrokeColor(255, 0, 0)
pdf.SetLineWidth(2)
pdf.SetFillColor(0, 255, 0)
pdf.Polygon([]gopdf.Point{{X: 10, Y: 30}, {X: 585, Y: 200}, {X: 585, Y: 250}}, "DF")
```

### Draw rectangle with round corner

```go
pdf.SetStrokeColor(255, 0, 0)
pdf.SetLineWidth(2)
pdf.SetFillColor(0, 255, 0)
err := pdf.Rectangle(196.6, 336.8, 398.3, 379.3, "DF", 3, 10)
if err != nil {
	return err
}
```

### Draw rectangle with round corner using CMYK color model

```go
pdf.SetStrokeColorCMYK(88, 49, 0, 0)
pdf.SetLineWidth(2)
pdf.SetFillColorCMYK(0, 5, 89, 0)
err := pdf.Rectangle(196.6, 336.8, 398.3, 379.3, "DF", 3, 10)
if err != nil {
	return err
}
```

### Rotation text or image

```go
pdf.SetXY(100, 100)
pdf.Rotate(270.0, 100.0, 100.0)
pdf.Text("Hello...")
pdf.RotateReset() //reset
```

### Set transparency

Read about [transparency in pdf](https://www.adobe.com/content/dam/acom/en/devnet/acrobat/pdfs/PDF32000_2008.pdf) `(page 320, section 11)`

```go
// alpha - value of transparency, can be between `0` and `1`
// blendMode - default value is `/Normal` - read about [blendMode and kinds of its](https://www.adobe.com/content/dam/acom/en/devnet/acrobat/pdfs/PDF32000_2008.pdf) `(page 325, section 11.3.5)`

transparency := gopdf.Transparency{
	Alpha: 0.5,
	BlendModeType: gopdf.NormalBlendMode,
}
pdf.SetTransparency(transparency)
```

### Password protection

```go
package main

import (
	"log"

	"github.com/signintech/gopdf"
)


func main() {

	pdf := gopdf.GoPdf{}
	pdf.Start(gopdf.Config{
		PageSize: *gopdf.PageSizeA4,
		Protection: gopdf.PDFProtectionConfig{
			UseProtection: true,
			Permissions: gopdf.PermissionsPrint | gopdf.PermissionsCopy | gopdf.PermissionsModify,
			OwnerPass:   []byte("123456"),
			UserPass:    []byte("123456789")},
	})

	pdf.AddPage()
	pdf.AddTTFFont("loma", "../ttf/loma.ttf")
	pdf.Cell(nil,"Hi")
	pdf.WritePdf("protect.pdf")
}

```

### Import existing PDF

Import existing PDF power by package [gofpdi](https://github.com/phpdave11/gofpdi) created by @phpdave11 (thank you :smile:)

```go
package main

import (
        "fmt"
        "github.com/signintech/gopdf"
        "io"
        "net/http"
        "os"
)

func main() {
        var err error

        // Download a Font
        fontUrl := "https://github.com/google/fonts/raw/main/ofl/daysone/DaysOne-Regular.ttf"
        if err = DownloadFile("example-font.ttf", fontUrl); err != nil {
            panic(err)
        }

        // Download a PDF
        fileUrl := "https://tcpdf.org/files/examples/E036_graphic_methods.pdf"
        if err = DownloadFile("example-pdf.pdf", fileUrl); err != nil {
            panic(err)
        }

        pdf := gopdf.GoPdf{}
        pdf.Start(gopdf.Config{PageSize: *gopdf.PageSizeA4})

        pdf.AddPage()

        err = pdf.AddTTFFont("daysone", "example-font.ttf")
        if err != nil {
            panic(err)
        }

        err = pdf.SetFont("daysone", "", 20)
        if err != nil {
            panic(err)
        }

        // Color the page
        pdf.SetLineWidth(0.1)
        pdf.SetFillColor(124, 252, 0) //setup fill color
        pdf.RectFromUpperLeftWithStyle(50, 100, 400, 600, "FD")
        pdf.SetFillColor(0, 0, 0)

        pdf.SetXY(50, 50)
        pdf.Cell(nil, "Import existing PDF into GoPDF Document")

        // Import page 1
        tpl1 := pdf.ImportPage("example-pdf.pdf", 1, "/MediaBox")

        // Draw pdf onto page
        pdf.UseImportedTemplate(tpl1, 50, 100, 400, 0)

        pdf.WritePdf("example.pdf")

}

// DownloadFile will download a url to a local file. It's efficient because it will
// write as it downloads and not load the whole file into memory.
func DownloadFile(filepath string, url string) error {
        // Get the data
        resp, err := http.Get(url)
        if err != nil {
            return err
        }
        defer resp.Body.Close()
        if resp.StatusCode != http.StatusOK {
            return fmt.Errorf("download %s: %s", url, resp.Status)
        }

        // Create the file
        out, err := os.Create(filepath)
        if err != nil {
            return err
        }
        defer out.Close()

        // Write the body to file
        _, err = io.Copy(out, resp.Body)
        return err
}

```

### Possible to set [Trim-box](https://wiki.scribus.net/canvas/PDF_Boxes_:_mediabox,_cropbox,_bleedbox,_trimbox,_artbox)

```go
package main

import (
	"log"

	"github.com/signintech/gopdf"
)

func main() {

    pdf := gopdf.GoPdf{}
    mm6ToPx := 22.68

    // Base trim-box
    pdf.Start(gopdf.Config{
        PageSize: *gopdf.PageSizeA4,
        TrimBox: gopdf.Box{Left: mm6ToPx, Top: mm6ToPx, Right: gopdf.PageSizeA4.W - mm6ToPx, Bottom: gopdf.PageSizeA4.H - mm6ToPx},
    })

    // Page trim-box
    opt := gopdf.PageOption{
        PageSize: gopdf.PageSizeA4,
        TrimBox: &gopdf.Box{Left: mm6ToPx, Top: mm6ToPx, Right: gopdf.PageSizeA4.W - mm6ToPx, Bottom: gopdf.PageSizeA4.H - mm6ToPx},
    }
    pdf.AddPageWithOption(opt)

    if err := pdf.AddTTFFont("serif", "test/res/LiberationSerif-Regular.ttf"); err != nil {
        log.Print(err.Error())
        return
    }

    if err := pdf.SetFont("serif", "", 14); err != nil {
        log.Print(err.Error())
        return
    }

    pdf.Cell(nil,"Hi")
    pdf.WritePdf("hello.pdf")
}

```

### Placeholder.

> this function(s) made for experimental. There may be changes in the future.

With the placeholder function(s), you can create a placeholder to define a position. To make room for text to be add later.

There are 2 related function(s):

- **PlaceHolderText(...)** used to create a placeholder to fill in text later. `placeHolderWidth` uses the document's configured unit (`UnitPT`, `UnitMM`, `UnitCM`, `UnitIN`, or `ConversionForUnit`).
- **FillInPlaceHoldText(...)** used for filling in text into the placeholder that was created with **PlaceHolderText**.

> **Migration note (`PlaceHolderText`, since `v0.42.0`):** If you use `UnitPT`, no changes are needed. If you use `UnitMM`, `UnitCM`, `UnitIN`, or `ConversionForUnit` and added a workaround to adjust `placeHolderWidth`, remove it and pass the real width in your document unit.

Use case: For example, when you want to print the "total number of pages" on every page in pdf file, but you don't know the "total number of pages" until you have created all the pages.
You can use **func PlaceHolderText** to create the point where you want "total number of pages" to be printed. And then when you have created all the pages so you know the "total number of pages", you call **FillInPlaceHoldText(...)**. This function will take the text (in this case, text is "total number of pages") replace at the point that been created since **func PlaceHolderText**.

```go
package main

import (
	"fmt"
	"log"

	"github.com/signintech/gopdf"
)

func main() {
	pdf := gopdf.GoPdf{}
	pdf.Start(gopdf.Config{PageSize: *gopdf.PageSizeA4})
	pdf.AddTTFFont("font1", "test/res/LiberationSerif-Regular.ttf")
	pdf.SetFont("font1", "", 14)

	for i := 0; i < 5; i++ {
		pdf.AddPage()
        	pdf.Br(20)
        	//create PlaceHolder
		err := pdf.PlaceHolderText("totalnumber", 30)
		if err != nil {
			log.Print(err.Error())
			return
		}

	}

    	//fillin text to PlaceHolder
	err := pdf.FillInPlaceHoldText("totalnumber",fmt.Sprintf("%d", 5), gopdf.Left)
	if err != nil {
		log.Print(err.Error())
		return
	}

	pdf.WritePdf("placeholder_text.pdf")
}
```

### Table Create

```go
package main

import "github.com/signintech/gopdf"

func main() {

	// Create a new PDF document
	pdf := &gopdf.GoPdf{}
	// Start the PDF with a custom page size (we'll adjust it later)
	pdf.Start(gopdf.Config{PageSize: gopdf.Rect{W: 430, H: 200}})
	// Add a new page to the document
	pdf.AddPage()

	pdf.AddTTFFont("font1", "test/res/LiberationSerif-Regular.ttf")
	pdf.SetFont("font1", "", 11)

	pdf.AddTTFFont("font2", "examples/outline_example/Ubuntu-L.ttf")
	pdf.SetFont("font2", "", 11)

	// Set the starting Y position for the table
	tableStartY := 10.0
	// Set the left margin for the table
	marginLeft := 10.0

	// Create a new table layout
	table := pdf.NewTableLayout(marginLeft, tableStartY, 25, 5)

	// Add columns to the table
	table.AddColumn("CODE", 50, "left")
	table.AddColumn("DESCRIPTION", 200, "left")
	table.AddColumn("QTY.", 40, "right")
	table.AddColumn("PRICE", 60, "right")
	table.AddColumn("TOTAL", 60, "right")

	// Add rows to the table
	table.AddRow([]string{"001", "Product A", "2", "10.00", "20.00"})
	table.AddRow([]string{"002", "Product B", "1", "15.00", "15.00"})
	table.AddRow([]string{"003", "Product C", "3", "5.00", "15.00"})

	// Set the style for table cells
	table.SetTableStyle(gopdf.CellStyle{
		BorderStyle: gopdf.BorderStyle{
			Top:    true,
			Left:   true,
			Bottom: true,
			Right:  true,
			Width:  1.0,
		},
		FillColor: gopdf.RGBColor{R: 255, G: 255, B: 255},
		TextColor: gopdf.RGBColor{R: 0, G: 0, B: 0},
		FontSize:  10,
	})

	// Set the style for table header
	table.SetHeaderStyle(gopdf.CellStyle{
		BorderStyle: gopdf.BorderStyle{
			Top:      true,
			Left:     true,
			Bottom:   true,
			Right:    true,
			Width:    2.0,
			RGBColor: gopdf.RGBColor{R: 100, G: 150, B: 255},
		},
		FillColor: gopdf.RGBColor{R: 255, G: 200, B: 200},
		TextColor: gopdf.RGBColor{R: 255, G: 100, B: 100},
		Font:      "font2",
		FontSize:  12,
	})

	table.SetCellStyle(gopdf.CellStyle{
		BorderStyle: gopdf.BorderStyle{
			Right:    true,
			Bottom:   true,
			Width:    0.5,
			RGBColor: gopdf.RGBColor{R: 0, G: 0, B: 0},
		},
		FillColor: gopdf.RGBColor{R: 255, G: 255, B: 255},
		TextColor: gopdf.RGBColor{R: 0, G: 0, B: 0},
		Font:      "font1",
		FontSize:  10,
	})

	// Draw the table
	table.DrawTable()


	// Save the PDF to the specified path
     pdf.WritePdf("table.pdf")

}
```

result:
![table](./examples/table/table_example.jpg)

visit https://github.com/oneplus1000/gopdfsample for more samples.

---

<a id="support-gopdf"></a>

### ❤️ Support gopdf

If [gopdf](https://github.com/signintech/gopdf) saved you some time, that's awesome.

If you'd like to sponsor the project, think of it as helping me justify to my wife why I'm still staring at PDF specs at midnight.

Your support mainly goes toward:

- ☕ coffee
- 🍜 snacks
- and the **"open source is important, I promise"**

👉 Sponsor here:  
https://github.com/sponsors/oneplus1000

If not, that's totally fine too.  
Enjoy the library and go build cool stuff.

---
