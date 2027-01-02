package outline_example

import (
	"bytes"
	"io/ioutil"
	"os"
	"path/filepath"
	"testing"
)

func TestOutlineExample(t *testing.T) {
	checkOutlinePDF(t, writeOutlineWithPosition)
}

func TestOutlineWithLevelExample(t *testing.T) {
	checkOutlinePDF(t, writeOutlineWithLevel)
}

func checkOutlinePDF(t *testing.T, write func(string) error) {
	t.Helper()
	dir, err := ioutil.TempDir("", "outline")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "outline.pdf")
	if err := write(path); err != nil {
		t.Fatal(err)
	}
	data, err := ioutil.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(data, []byte("/Outlines ")) || !bytes.HasSuffix(bytes.TrimSpace(data), []byte("%%EOF")) {
		t.Error("expected a complete PDF with an outline reference")
	}
}
