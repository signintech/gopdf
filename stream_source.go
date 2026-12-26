package gopdf

import "io"

// streamSource is a stream passed to gofpdi. gofpdi identifies a stream by the
// address of the *io.ReadSeeker it gets, but only holds on to the reader. Keeping
// the pointer in the reader stops the address from being reused for another stream
// for as long as the importer, which can outlive the document.
type streamSource struct {
	io.ReadSeeker
	ptr *io.ReadSeeker
}

func newStreamSource(r io.ReadSeeker) *streamSource {
	src := &streamSource{ReadSeeker: r}
	rs := io.ReadSeeker(src)
	src.ptr = &rs
	return src
}

// setSourceStream sets the stream that fpdi imports from. The stream is only
// parsed again if sourceStream holds another reader than last time.
func (gp *GoPdf) setSourceStream(sourceStream *io.ReadSeeker) {
	src, ok := gp.streamSources[sourceStream]
	if !ok || !isSameReader(src.ReadSeeker, *sourceStream) {
		src = newStreamSource(*sourceStream)
		gp.streamSources[sourceStream] = src
	}
	gp.fpdi.SetSourceStream(src.ptr)
}

// isSameReader reports whether a and b are the same reader. Readers of a type that
// can't be compared, for which == panics, count as different.
func isSameReader(a, b io.ReadSeeker) (same bool) {
	defer func() { recover() }()
	return a == b
}
