package gopdf

import (
	"bytes"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

func TestUnicodeMapWritesSurrogatePairs(t *testing.T) {
	subset := &SubsetFontObj{CharacterToGlyphIndex: NewMapOfCharacterToGlyphIndex()}
	subset.CharacterToGlyphIndex.Set('A', 36)
	subset.CharacterToGlyphIndex.Set(0x10300, 500) // OLD ITALIC LETTER A
	subset.CharacterToGlyphIndex.Set(0x1F600, 501) // GRINNING FACE
	u := UnicodeMap{PtrToSubsetFontObj: subset}

	var buf bytes.Buffer
	if err := u.write(&buf, 1); err != nil {
		t.Fatal(err)
	}
	cmap := buf.String()
	for _, want := range []string{"<0024><0024><0041>", "<01F4><01F4><D800DF00>", "<01F5><01F5><D83DDE00>"} {
		if !strings.Contains(cmap, want) {
			t.Errorf("ToUnicode CMap lacks %s:\n%s", want, cmap)
		}
	}
}

func TestStreamLengthMatchesStreamData(t *testing.T) {
	pdf := GoPdf{}
	pdf.Start(Config{PageSize: *PageSizeA4})
	pdf.AddPage()
	if err := pdf.AddTTFFont("LiberationSerif", "./test/res/LiberationSerif-Regular.ttf"); err != nil {
		t.Fatal(err)
	}
	if err := pdf.SetFont("LiberationSerif", "", 14); err != nil {
		t.Fatal(err)
	}
	if err := pdf.Text("Hello World"); err != nil {
		t.Fatal(err)
	}
	data, err := pdf.GetBytesPdfReturnErr()
	if err != nil {
		t.Fatal(err)
	}

	streams := regexp.MustCompile(`/Length (\d+)[^\d][^>]*>>\s*stream\n`).FindAllSubmatchIndex(data, -1)
	if len(streams) == 0 {
		t.Fatal("no streams found")
	}
	for _, m := range streams {
		want, err := strconv.Atoi(string(data[m[2]:m[3]]))
		if err != nil {
			t.Fatal(err)
		}
		got := bytes.Index(data[m[1]:], []byte("\nendstream"))
		if got != want {
			t.Errorf("stream at offset %d: /Length is %d, stream has %d bytes", m[1], want, got)
		}
	}
}
