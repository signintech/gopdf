package gopdf

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"image"
	"image/color"
	"image/png"
	"io"
	"strings"
	"testing"
)

// pngChunk builds a PNG chunk with a valid CRC.
func pngChunk(typ string, data []byte) []byte {
	var b bytes.Buffer
	if err := binary.Write(&b, binary.BigEndian, uint32(len(data))); err != nil {
		panic(err)
	}
	b.WriteString(typ)
	b.Write(data)
	crc := crc32.NewIEEE()
	crc.Write([]byte(typ))
	crc.Write(data)
	if err := binary.Write(&b, binary.BigEndian, crc.Sum32()); err != nil {
		panic(err)
	}
	return b.Bytes()
}

// pngWithTrns encodes img as PNG and inserts a tRNS chunk right after IHDR.
func pngWithTrns(t *testing.T, img image.Image, trns []byte) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatalf("encode png: %v", err)
	}
	raw := b.Bytes()
	// A PNG signature is 8 bytes and the IHDR chunk is always first and 25 bytes long.
	const sigAndIHDR = 8 + 25
	var out bytes.Buffer
	out.Write(raw[:sigAndIHDR])
	out.Write(pngChunk("tRNS", trns))
	out.Write(raw[sigAndIHDR:])
	return out.Bytes()
}

func TestParsePngShortTrnsReturnsError(t *testing.T) {
	gray := image.NewGray(image.Rect(0, 0, 1, 1))
	gray.SetGray(0, 0, color.Gray{Y: 7})
	rgba := image.NewRGBA(image.Rect(0, 0, 1, 1))
	rgba.SetRGBA(0, 0, color.RGBA{R: 1, G: 2, B: 3, A: 255})

	cases := []struct {
		name string
		img  image.Image
		trns []byte
	}{
		{"grayscale truncated", gray, []byte{0x00}},
		{"grayscale empty", gray, nil},
		{"truecolor truncated", rgba, []byte{0x00, 0x01}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			raw := pngWithTrns(t, tc.img, tc.trns)
			if _, err := parseImg(bytes.NewReader(raw)); err == nil {
				t.Fatal("expected an error for a truncated tRNS chunk, got nil")
			}
		})
	}
}

func TestParsePngTrnsColorKey(t *testing.T) {
	gray := image.NewGray(image.Rect(0, 0, 1, 1))
	gray.SetGray(0, 0, color.Gray{Y: 7})
	rgba := image.NewRGBA(image.Rect(0, 0, 1, 1))
	rgba.SetRGBA(0, 0, color.RGBA{R: 1, G: 2, B: 3, A: 255})

	cases := []struct {
		name string
		img  image.Image
		trns []byte
		want []byte
	}{
		{"grayscale", gray, []byte{0x00, 0x2a}, []byte{0x2a}},
		{"truecolor", rgba, []byte{0x00, 0x11, 0x00, 0x22, 0x00, 0x33}, []byte{0x11, 0x22, 0x33}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			raw := pngWithTrns(t, tc.img, tc.trns)
			info, err := parseImg(bytes.NewReader(raw))
			if err != nil {
				t.Fatalf("parseImg: %v", err)
			}
			if !bytes.Equal(info.trns, tc.want) {
				t.Fatalf("trns = %v, want %v", info.trns, tc.want)
			}
		})
	}
}

// indexedPng encodes a 3x2 PNG with a palette of colors that have the given
// alpha values. Its pixels use the entries of the palette in turn.
func indexedPng(t *testing.T, alpha []byte) []byte {
	t.Helper()
	var palette color.Palette
	for i, a := range alpha {
		palette = append(palette, color.NRGBA{R: byte(i), G: 10, B: 20, A: a})
	}
	img := image.NewPaletted(image.Rect(0, 0, 3, 2), palette)
	for i := range img.Pix {
		img.Pix[i] = byte(i % len(alpha))
	}
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatalf("encode png: %v", err)
	}
	return b.Bytes()
}

func TestParsePngPaletteAlpha(t *testing.T) {
	// More than 16 colors make an 8-bit image, fewer than 5 a 2-bit one.
	manyColors := make([]byte, 20)
	copy(manyColors, []byte{0, 0, 51, 102, 255, 204})

	cases := []struct {
		name  string
		alpha []byte
		want  []byte // rows of the soft mask, each after a filter type byte
	}{
		{"partly transparent", []byte{0, 128, 255}, []byte{0, 0, 128, 255, 0, 0, 128, 255}},
		{"no hidden color", []byte{64, 255}, []byte{0, 64, 255, 64, 0, 255, 64, 255}},
		{"two hidden colors", []byte{0, 0, 255}, []byte{0, 0, 0, 255, 0, 0, 0, 255}},
		{"opaque colors at the end", []byte{128, 255, 255}, []byte{0, 128, 255, 255, 0, 128, 255, 255}},
		{"8-bit", manyColors, []byte{0, 0, 0, 51, 0, 102, 255, 204}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			info, err := parseImg(bytes.NewReader(indexedPng(t, tc.alpha)))
			if err != nil {
				t.Fatalf("parseImg: %v", err)
			}
			zr, err := zlib.NewReader(bytes.NewReader(info.smask))
			if err != nil {
				t.Fatalf("soft mask: %v", err)
			}
			got, err := io.ReadAll(zr)
			if err != nil {
				t.Fatalf("soft mask: %v", err)
			}
			if !bytes.Equal(got, tc.want) {
				t.Errorf("soft mask = %v, want %v", got, tc.want)
			}
			if len(info.trns) > 0 {
				t.Errorf("trns = %v, want none next to a soft mask", info.trns)
			}
		})
	}

	// One hidden color and otherwise opaque ones need only a color key mask.
	info, err := parseImg(bytes.NewReader(indexedPng(t, []byte{255, 0, 255})))
	if err != nil {
		t.Fatalf("parseImg: %v", err)
	}
	if !bytes.Equal(info.trns, []byte{1}) || len(info.smask) > 0 {
		t.Errorf("trns = %v and a soft mask of %d bytes, want trns [1] and no soft mask", info.trns, len(info.smask))
	}
}

func TestPngPaletteAlphaInPdf(t *testing.T) {
	raw := indexedPng(t, []byte{0, 128, 255})
	draw := func(config ImageConfig) (string, error) {
		holder, err := ImageHolderByBytes(raw)
		if err != nil {
			return "", err
		}
		var pdf GoPdf
		pdf.Start(Config{PageSize: *PageSizeA4, Image: config})
		pdf.AddPage()
		if err := pdf.ImageByHolder(holder, 0, 0, &Rect{W: 10, H: 10}); err != nil {
			return "", err
		}
		out, err := pdf.GetBytesPdfReturnErr()
		return string(out), err
	}

	out, err := draw(ImageConfig{})
	if err != nil {
		t.Fatalf("draw: %v", err)
	}
	if !strings.Contains(out, "/ColorSpace [/Indexed") || !strings.Contains(out, "/SMask ") || strings.Contains(out, "/Mask [") {
		t.Error("want an indexed image with a soft mask and no color key mask")
	}

	// The soft mask takes 2*(1+3) bytes.
	if _, err := draw(ImageConfig{MaxPngDecompressedSize: 8}); err != nil {
		t.Errorf("soft mask of the maximum size: %v", err)
	}
	if _, err := draw(ImageConfig{MaxPngDecompressedSize: 7}); err == nil {
		t.Error("expected error when the soft mask exceeds MaxPngDecompressedSize, got nil")
	}
}

func TestImageTrnsFiles(t *testing.T) {
	badFilePaths := []string{
		"test/res/bad_trns_grayscale_truncated.png",
		"test/res/bad_trns_grayscale_empty.png",
		"test/res/bad_trns_truecolor_truncated.png",
	}

	goodFilePaths := []string{
		"test/res/good_trns_grayscale_valid.png",
	}
	for _, path := range badFilePaths {
		t.Run(path, func(t *testing.T) {
			var pdf GoPdf
			pdf.Start(Config{PageSize: *PageSizeA4})
			pdf.AddPage()
			err := pdf.Image(path, 0, 0, &Rect{W: 10, H: 10})
			if err == nil {
				t.Fatalf("expected error for %s, got nil", path)
			}
			if !strings.Contains(err.Error(), "invalid tRNS chunk length") {
				t.Fatalf("expected invalid tRNS chunk length error for %s, got: %v", path, err)
			}
		})
	}

	for _, path := range goodFilePaths {
		t.Run(path, func(t *testing.T) {
			var pdf GoPdf
			pdf.Start(Config{PageSize: *PageSizeA4})
			pdf.AddPage()
			if err := pdf.Image(path, 0, 0, &Rect{W: 10, H: 10}); err != nil {
				t.Fatalf("unexpected error for %s: %v", path, err)
			}
		})
	}
}

func TestReadBytesInvalidLength(t *testing.T) {
	for _, n := range []uint{4, 1 << 30, 0xffffffff} {
		if _, err := readBytes(bytes.NewReader([]byte{1, 2, 3}), n); err == nil {
			t.Fatalf("readBytes(len=%d): expected error, got nil", n)
		}
	}
}

func TestParsePngOversizedChunkLength(t *testing.T) {
	var valid bytes.Buffer
	if err := png.Encode(&valid, image.NewGray(image.Rect(0, 0, 1, 1))); err != nil {
		t.Fatalf("encode png: %v", err)
	}
	sigAndIHDR := valid.Bytes()[:8+25]

	for _, chunkType := range []string{"PLTE", "tRNS", "IDAT"} {
		t.Run(chunkType, func(t *testing.T) {
			var raw bytes.Buffer
			raw.Write(sigAndIHDR)
			_ = binary.Write(&raw, binary.BigEndian, uint32(0xffffffff))
			raw.WriteString(chunkType)

			if _, err := parseImg(bytes.NewReader(raw.Bytes())); err == nil {
				t.Fatalf("expected error for oversized %s chunk, got nil", chunkType)
			}
		})
	}
}

func TestParsePngAlphaZlibBombAndTruncated(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 1, 1))
	img.SetRGBA(0, 0, color.RGBA{R: 1, G: 2, B: 3, A: 128})
	var valid bytes.Buffer
	if err := png.Encode(&valid, img); err != nil {
		t.Fatalf("encode png: %v", err)
	}
	sigAndIHDR := valid.Bytes()[:8+25]

	cases := []struct {
		name    string
		payload []byte
		wantEOF bool
	}{
		{"zlib bomb", make([]byte, 1<<20), false},
		{"truncated IDAT", []byte{0, 1}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			idat, err := compress(tc.payload)
			if err != nil {
				t.Fatalf("compress: %v", err)
			}
			var raw bytes.Buffer
			raw.Write(sigAndIHDR)
			raw.Write(pngChunk("IDAT", idat))
			raw.Write(pngChunk("IEND", nil))

			_, err = parseImg(bytes.NewReader(raw.Bytes()))
			if err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
			if tc.wantEOF && !errors.Is(err, io.ErrUnexpectedEOF) {
				t.Fatalf("expected ErrUnexpectedEOF, got %v", err)
			}
		})
	}
}

func TestPngExpectedSizeExceedsLimit(t *testing.T) {
	if _, err := pngExpectedSize(20000, 20000, 8, 6, defaultMaxPngDecompressedSize); err == nil {
		t.Fatal("expected error when PNG decompressed size exceeds limit, got nil")
	}
}

func TestConfigImageMaxPngDecompressedSize(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 10, 10)) // expectedSize = 10*(1+4*10) = 410 bytes
	img.SetRGBA(0, 0, color.RGBA{R: 1, G: 2, B: 3, A: 128})
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("encode png: %v", err)
	}
	holder, err := ImageHolderByBytes(buf.Bytes())
	if err != nil {
		t.Fatalf("ImageHolderByBytes: %v", err)
	}

	var pdf GoPdf
	pdf.Start(Config{
		PageSize: *PageSizeA4,
		Image:    ImageConfig{MaxPngDecompressedSize: 100},
	})
	pdf.AddPage()
	if err := pdf.ImageByHolder(holder, 0, 0, &Rect{W: 10, H: 10}); err == nil {
		t.Fatal("expected error when alpha PNG exceeds Config.Image.MaxPngDecompressedSize, got nil")
	}
}

func TestPNG16BitSamples(t *testing.T) {
	gray := image.NewGray16(image.Rect(0, 0, 2, 1))
	gray.SetGray16(1, 0, color.Gray16{Y: 0xffff})
	rgb := image.NewRGBA64(image.Rect(0, 0, 1, 1))
	rgb.SetRGBA64(0, 0, color.RGBA64{R: 1, G: 256, B: 65535, A: 65535})
	for _, tc := range []struct {
		img   image.Image
		space string
		key   []byte
		mask  string
	}{
		{gray, "DeviceGray", []byte{0xff, 0xff}, "/Mask [ 65535 65535 ]"},
		{rgb, "DeviceRGB", []byte{0, 1, 1, 0, 255, 255}, "/Mask [ 1 1 256 256 65535 65535 ]"},
	} {
		t.Run(tc.space, func(t *testing.T) {
			raw := pngWithTrns(t, tc.img, tc.key)
			info, err := parseImg(bytes.NewReader(raw))
			if err != nil {
				t.Fatal(err)
			}
			if info.colspace != tc.space || info.bitsPerComponent != "16" {
				t.Fatalf("got %s at %s bits", info.colspace, info.bitsPerComponent)
			}
			var props bytes.Buffer
			if err := writeImgProps(&props, info, false); err != nil {
				t.Fatal(err)
			}
			fields := strings.Join(strings.Fields(props.String()), " ")
			if strings.Count(fields, "/BitsPerComponent 16") != 2 || !strings.Contains(fields, tc.mask) {
				t.Fatalf("unexpected image properties: %s", fields)
			}
		})
	}
}

func TestImageFromGray16(t *testing.T) {
	img := image.NewGray16(image.Rect(0, 0, 2, 1))
	img.SetGray16(1, 0, color.Gray16{Y: 0xffff})
	var pdf GoPdf
	pdf.Start(Config{PageSize: *PageSizeA4})
	pdf.AddPage()
	if err := pdf.ImageFrom(img, 0, 0, &Rect{W: 20, H: 10}); err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(pdf.GetBytesPdf(), []byte("/BitsPerComponent 16")) {
		t.Fatal("missing 16-bit image in PDF")
	}
}
