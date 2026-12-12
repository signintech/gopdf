package gopdf

import "testing"

func appendU16(b *[]byte, v uint16) { *b = append(*b, byte(v>>8), byte(v)) }
func appendU32(b *[]byte, v uint32) {
	*b = append(*b, byte(v>>24), byte(v>>16), byte(v>>8), byte(v))
}
func appendS16(b *[]byte, v int16) { appendU16(b, uint16(v)) }

// buildMalformedCmapTTF builds a minimal TTF whose cmap format 4 subtable has a
// single segment [0x0020, 0x0040] without the 0xFFFF sentinel.
func buildMalformedCmapTTF() []byte {
	var head []byte
	appendU32(&head, 0x00010000)
	appendU32(&head, 0x00010000)
	appendU32(&head, 0)
	appendU32(&head, 0x5F0F3CF5)
	appendU16(&head, 0)
	appendU16(&head, 1000)
	appendU32(&head, 0)
	appendU32(&head, 0)
	appendU32(&head, 0)
	appendU32(&head, 0)
	appendS16(&head, 0)
	appendS16(&head, 0)
	appendS16(&head, 100)
	appendS16(&head, 100)
	appendU16(&head, 0)
	appendU16(&head, 8)
	appendS16(&head, 2)
	appendS16(&head, 0)
	appendS16(&head, 0)

	var hhea []byte
	appendU32(&hhea, 0x00010000)
	appendS16(&hhea, 800)
	appendS16(&hhea, -200)
	appendS16(&hhea, 0)
	appendU16(&hhea, 1000)
	appendS16(&hhea, 0)
	appendS16(&hhea, 0)
	appendS16(&hhea, 100)
	appendS16(&hhea, 1)
	for i := 0; i < 7; i++ {
		appendS16(&hhea, 0)
	}
	appendU16(&hhea, 1)

	var maxp []byte
	appendU32(&maxp, 0x00005000)
	appendU16(&maxp, 1)

	var hmtx []byte
	appendU16(&hmtx, 500)
	appendS16(&hmtx, 0)

	var cmap []byte
	appendU16(&cmap, 0)
	appendU16(&cmap, 1)
	appendU16(&cmap, 3)
	appendU16(&cmap, 1)
	appendU32(&cmap, 12)
	appendU16(&cmap, 4)
	appendU16(&cmap, 24)
	appendU16(&cmap, 0)
	appendU16(&cmap, 2)
	appendU16(&cmap, 2)
	appendU16(&cmap, 0)
	appendU16(&cmap, 0)
	appendU16(&cmap, 0x0040) // EndCount without 0xFFFF sentinel
	appendU16(&cmap, 0)
	appendU16(&cmap, 0x0020) // StartCount
	appendU16(&cmap, 0)
	appendU16(&cmap, 0)

	var name []byte
	appendU16(&name, 0)
	appendU16(&name, 1)
	appendU16(&name, 18)
	appendU16(&name, 3)
	appendU16(&name, 1)
	appendU16(&name, 0x0409)
	appendU16(&name, 6)
	appendU16(&name, 4)
	appendU16(&name, 0)
	name = append(name, []byte("Test")...)

	os2 := make([]byte, 78)

	var post []byte
	appendU32(&post, 0x00030000)
	appendS16(&post, 0)
	appendS16(&post, 0)
	appendS16(&post, -100)
	appendS16(&post, 50)
	appendU32(&post, 0)

	var loca []byte
	appendU16(&loca, 0)

	tables := []struct {
		tag  string
		data []byte
	}{
		{"head", head}, {"hhea", hhea}, {"maxp", maxp}, {"hmtx", hmtx},
		{"cmap", cmap}, {"name", name}, {"OS/2", os2}, {"post", post}, {"loca", loca},
	}
	num := len(tables)
	cur := 12 + 16*num
	var out []byte
	appendU32(&out, 0x00010000)
	appendU16(&out, uint16(num))
	appendU16(&out, 0)
	appendU16(&out, 0)
	appendU16(&out, 0)
	for _, tb := range tables {
		out = append(out, []byte(tb.tag)...)
		appendU32(&out, 0)
		appendU32(&out, uint32(cur))
		appendU32(&out, uint32(len(tb.data)))
		cur += (len(tb.data) + 3) &^ 3
	}
	for _, tb := range tables {
		out = append(out, tb.data...)
		for len(out)%4 != 0 {
			out = append(out, 0)
		}
	}
	return out
}

func TestSubsetFontCmapFormat4MissingSentinelNoPanic(t *testing.T) {
	var sf SubsetFontObj
	sf.SetTtfFontOption(TtfOption{})
	sf.SetFamily("malformed")
	sf.CharacterToGlyphIndex = NewMapOfCharacterToGlyphIndex()

	if err := sf.SetTTFData(buildMalformedCmapTTF()); err != nil {
		t.Fatalf("SetTTFData: %v", err)
	}

	// Unpatched v0.38.7 panics here: runtime error: index out of range [1] with length 1
	_, err := sf.CharCodeToGlyphIndex('A')
	if err != ErrGlyphNotFound {
		t.Fatalf("expected ErrGlyphNotFound, got %v", err)
	}
}
