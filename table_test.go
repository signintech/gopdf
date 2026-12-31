package gopdf_test

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/signintech/gopdf"
)

func TestTable(t *testing.T) {
	// Create a new PDF document
	pdf := &gopdf.GoPdf{}
	// Start the PDF with a custom page size (we'll adjust it later)
	pdf.Start(gopdf.Config{PageSize: gopdf.Rect{W: 430, H: 200}})
	// Add a new page to the document
	pdf.AddPage()

	err := pdf.AddTTFFont("LiberationSerif-Regular", "./test/res/LiberationSerif-Regular.ttf")
	if err != nil {
		t.Fatalf("Error loading font: %v", err)
		return
	}

	err = pdf.SetFont("LiberationSerif-Regular", "", 11)
	if err != nil {
		t.Fatalf("Error set font: %v", err)
		return
	}
	err = pdf.AddTTFFont("Ubuntu-L.ttf", "./examples/outline_example/Ubuntu-L.ttf")
	if err != nil {
		t.Fatalf("Error loading font: %v", err)
		return
	}

	err = pdf.SetFont("Ubuntu-L.ttf", "", 11)
	if err != nil {
		t.Fatalf("Error set font: %v", err)
		return
	}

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
		Font:      "Ubuntu-L.ttf",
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
		Font:      "LiberationSerif-Regular",
		FontSize:  10,
	})

	// Draw the table
	err = table.DrawTable()
	if err != nil {
		t.Errorf("Error drawing table: %v", err)
	}

	// Save the PDF to the specified path
	err = pdf.WritePdf("examples/table/example_table.pdf")
	if err != nil {
		t.Errorf("Error saving PDF: %v", err)
	}
}

func TestTableCenter(t *testing.T) {
	// Create a new PDF document
	pdf := &gopdf.GoPdf{}
	// Start the PDF with a custom page size (we'll adjust it later)
	pdf.Start(gopdf.Config{PageSize: gopdf.Rect{W: 430, H: 200}})
	// Add a new page to the document
	pdf.AddPage()

	err := pdf.AddTTFFont("LiberationSerif-Regular", "./test/res/LiberationSerif-Regular.ttf")
	if err != nil {
		t.Fatalf("Error loading font: %v", err)
		return
	}

	err = pdf.SetFont("LiberationSerif-Regular", "", 11)
	if err != nil {
		t.Fatalf("Error set font: %v", err)
		return
	}
	err = pdf.AddTTFFont("Ubuntu-L.ttf", "./examples/outline_example/Ubuntu-L.ttf")
	if err != nil {
		t.Fatalf("Error loading font: %v", err)
		return
	}

	err = pdf.SetFont("Ubuntu-L.ttf", "", 11)
	if err != nil {
		t.Fatalf("Error set font: %v", err)
		return
	}

	// Set the starting Y position for the table
	tableStartY := 10.0
	// Set the left margin for the table
	marginLeft := 10.0

	// Create a new table layout
	table := pdf.NewTableLayout(marginLeft, tableStartY, 25, 5)

	// Add columns to the table
	table.AddColumn("CODE", 50, "center")
	table.AddColumn("DESCRIPTION", 200, "center")
	table.AddColumn("QTY.", 40, "center")
	table.AddColumn("PRICE", 60, "center")
	table.AddColumn("TOTAL", 60, "center")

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
		Font:      "Ubuntu-L.ttf",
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
		Font:      "LiberationSerif-Regular",
		FontSize:  10,
	})

	// Draw the table
	err = table.DrawTable()
	if err != nil {
		t.Errorf("Error drawing table: %v", err)
	}

	// Save the PDF to the specified path
	err = pdf.WritePdf("examples/table/example_table_center.pdf")
	if err != nil {
		t.Errorf("Error saving PDF: %v", err)
	}
}

func TestTableWithStyledRows(t *testing.T) {
	// Create a new PDF document
	pdf := &gopdf.GoPdf{}
	// Start the PDF with a custom page size (we'll adjust it later)
	pdf.Start(gopdf.Config{PageSize: gopdf.Rect{W: 430, H: 200}})
	// Add a new page to the document
	pdf.AddPage()

	err := pdf.AddTTFFont("LiberationSerif-Regular", "./test/res/LiberationSerif-Regular.ttf")
	if err != nil {
		t.Fatalf("Error loading font: %v", err)
		return
	}

	err = pdf.SetFont("LiberationSerif-Regular", "", 11)
	if err != nil {
		t.Fatalf("Error set font: %v", err)
		return
	}
	err = pdf.AddTTFFont("Ubuntu-L.ttf", "./examples/outline_example/Ubuntu-L.ttf")
	if err != nil {
		t.Fatalf("Error loading font: %v", err)
		return
	}

	err = pdf.SetFont("Ubuntu-L.ttf", "", 11)
	if err != nil {
		t.Fatalf("Error set font: %v", err)
		return
	}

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
	table.AddStyledRow([]gopdf.RowCell{
		gopdf.NewRowCell("001", gopdf.CellStyle{
			TextColor: gopdf.RGBColor{R: 255, G: 0, B: 0},
		}),
		gopdf.NewRowCell("Product A", gopdf.CellStyle{
			TextColor: gopdf.RGBColor{R: 255, G: 0, B: 0},
		}),
		gopdf.NewRowCell("2", gopdf.CellStyle{
			TextColor: gopdf.RGBColor{R: 255, G: 0, B: 0},
		}),
		gopdf.NewRowCell("10.00", gopdf.CellStyle{
			TextColor: gopdf.RGBColor{R: 255, G: 0, B: 0},
		}),
		gopdf.NewRowCell("20.00", gopdf.CellStyle{
			TextColor: gopdf.RGBColor{R: 255, G: 0, B: 0},
		}),
	})
	table.AddStyledRow([]gopdf.RowCell{
		gopdf.NewRowCell("002", gopdf.CellStyle{
			TextColor: gopdf.RGBColor{R: 0, G: 255, B: 0},
		}),
		gopdf.NewRowCell("Product B", gopdf.CellStyle{
			TextColor: gopdf.RGBColor{R: 0, G: 255, B: 0},
		}),
		gopdf.NewRowCell("1", gopdf.CellStyle{
			TextColor: gopdf.RGBColor{R: 0, G: 255, B: 0},
		}),
		gopdf.NewRowCell("15.00", gopdf.CellStyle{
			TextColor: gopdf.RGBColor{R: 0, G: 255, B: 0},
		}),
		gopdf.NewRowCell("15.00", gopdf.CellStyle{
			TextColor: gopdf.RGBColor{R: 0, G: 255, B: 0},
		}),
	})
	table.AddStyledRow([]gopdf.RowCell{
		gopdf.NewRowCell("003", gopdf.CellStyle{
			TextColor: gopdf.RGBColor{R: 255, G: 0, B: 0},
		}),
		gopdf.NewRowCell("Product C", gopdf.CellStyle{
			TextColor: gopdf.RGBColor{R: 0, G: 255, B: 0},
		}),
		gopdf.NewRowCell("3", gopdf.CellStyle{
			TextColor: gopdf.RGBColor{R: 0, G: 0, B: 255},
		}),
		gopdf.NewRowCell("5.00", gopdf.CellStyle{
			TextColor: gopdf.RGBColor{R: 255, G: 0, B: 0},
		}),
		gopdf.NewRowCell("15.00", gopdf.CellStyle{
			TextColor: gopdf.RGBColor{R: 0, G: 255, B: 0},
		}),
	})

	table.AddRow([]string{"004", "Product D", "7", "51.00", "1.00"})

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
		Font:      "Ubuntu-L.ttf",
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
		Font:      "LiberationSerif-Regular",
		FontSize:  10,
	})

	// Draw the table
	err = table.DrawTable()
	if err != nil {
		t.Errorf("Error drawing table: %v", err)
	}

	// Save the PDF to the specified path
	err = pdf.WritePdf("examples/table/example_table_with_styled_row.pdf")
	if err != nil {
		t.Errorf("Error saving PDF: %v", err)
	}
}

// tableTextX finds a single-glyph label in this one-font PDF, using its
// ToUnicode mapping to identify the text actually painted at each position.
func tableTextX(t *testing.T, data []byte, label string) float64 {
	t.Helper()
	mapping := fmt.Sprintf(`(?m)^<([0-9A-F]{4})><[0-9A-F]{4}><%04X>$`, label[0])
	glyph := regexp.MustCompile(mapping).FindSubmatch(data)
	if glyph == nil {
		t.Fatalf("no ToUnicode mapping for %q", label)
	}
	pattern := fmt.Sprintf(`(?m)^BT\n([0-9.]+) [0-9.]+ TD\n[^[]*\[<%s>\] TJ\nET$`, glyph[1])
	runs := regexp.MustCompile(pattern).FindAllSubmatch(data, -1)
	if len(runs) != 1 {
		t.Fatalf("got %d text runs for %q, want one", len(runs), label)
	}
	x, err := strconv.ParseFloat(string(runs[0][1]), 64)
	if err != nil {
		t.Fatal(err)
	}
	return x
}

func TestTableHeaderHeight(t *testing.T) {
	for _, tc := range []struct {
		name         string
		height, want float64
	}{
		{"default", 0, 25},
		{"negative", -1, 25},
		{"shorter", 18, 18},
		{"taller", 40, 40},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var pdf gopdf.GoPdf
			pdf.Start(gopdf.Config{PageSize: gopdf.Rect{W: 200, H: 200}})
			pdf.AddPage()
			pdf.SetNoCompression()
			if err := pdf.AddTTFFont("serif", "./test/res/LiberationSerif-Regular.ttf"); err != nil {
				t.Fatal(err)
			}
			if err := pdf.SetFont("serif", "", 10); err != nil {
				t.Fatal(err)
			}

			table := pdf.NewTableLayoutWithOptions(10, 10, 25, 2, gopdf.TableLayoutOptions{HeaderHeight: tc.height})
			table.AddColumn("Header", 80, "left")
			table.AddRow([]string{"Body"})
			// Different line widths distinguish the outer border from the header.
			table.SetTableStyle(gopdf.CellStyle{BorderStyle: gopdf.BorderStyle{Bottom: true, Width: 2}})
			table.SetCellStyle(gopdf.CellStyle{FillColor: gopdf.RGBColor{R: 255}})
			if err := table.DrawTable(); err != nil {
				t.Fatal(err)
			}
			data, err := pdf.GetBytesPdfReturnErr()
			if err != nil {
				t.Fatal(err)
			}

			// PDF coordinates are measured from the bottom of the page.
			y := 200 - 10 - tc.want
			content := string(data)
			for _, op := range []string{
				fmt.Sprintf("10.00 %.2f 80.00 %.2f re f", y, tc.want), // header
				fmt.Sprintf("9.75 %.2f m 90.25 %.2f l S", y, y),       // header border
				fmt.Sprintf("10.00 %.2f 80.00 25.00 re f", y-25),      // body
				fmt.Sprintf("10.00 %.2f 80.00 25.00 re f", y-50),      // empty row
				fmt.Sprintf("9.00 %.2f m 91.00 %.2f l S", y-50, y-50), // outer border
			} {
				if !strings.Contains(content, op) {
					t.Errorf("missing PDF operation %q", op)
				}
			}
		})
	}
}

func TestTableHeaderAlignment(t *testing.T) {
	const startX, columnWidth, padding = 10.0, 60.0, 2.0
	headers := []string{"L", "C", "R"}
	body := []string{"l", "c", "r"}

	for _, tc := range []struct {
		name          string
		options       *gopdf.TableLayoutOptions
		columnHeaders bool
	}{
		{"default", nil, false},
		{"zero options", &gopdf.TableLayoutOptions{}, false},
		{"column-aligned headers", &gopdf.TableLayoutOptions{AlignHeadersWithColumns: true}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			check := func(err error) {
				t.Helper()
				if err != nil {
					t.Fatal(err)
				}
			}
			var pdf gopdf.GoPdf
			pdf.Start(gopdf.Config{Unit: gopdf.UnitPT, PageSize: *gopdf.PageSizeA4})
			pdf.AddPage()
			pdf.SetNoCompression()
			check(pdf.AddTTFFont("serif", "./test/res/LiberationSerif-Regular.ttf"))
			check(pdf.SetFont("serif", "", 12))

			var table gopdf.TableLayout
			if tc.options == nil {
				table = pdf.NewTableLayout(startX, 10, 25, 1)
			} else {
				table = pdf.NewTableLayoutWithOptions(startX, 10, 25, 1, *tc.options)
			}
			for col, align := range []string{"left", "center", "right"} {
				table.AddColumn(headers[col], columnWidth, align)
			}
			table.AddRow(body)
			check(table.DrawTable())
			data, err := pdf.GetBytesPdfReturnErr()
			check(err)

			for row, labels := range [][]string{headers, body} {
				for col, label := range labels {
					width, err := pdf.MeasureTextWidth(label)
					check(err)
					center := (columnWidth - width) / 2
					offset := center
					if row == 1 || tc.columnHeaders {
						offsets := [...]float64{padding, center, columnWidth - padding - width}
						offset = offsets[col]
					}
					want := startX + float64(col)*columnWidth + offset
					got := tableTextX(t, data, label)
					// The PDF writer rounds text coordinates to two decimal places.
					if math.Abs(got-want) > 0.01 {
						t.Errorf("text %q in column %d: x = %.2f, want %.2f", label, col, got, want)
					}
				}
			}
		})
	}
}
