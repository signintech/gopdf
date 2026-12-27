package gopdf

import (
	"errors"
	"io"
	"testing"
)

type failingDestinationWriter struct {
	err error
}

func (w failingDestinationWriter) Write([]byte) (int, error) {
	return 0, w.err
}

type shortDestinationWriter struct{}

func (shortDestinationWriter) Write(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	return len(p) - 1, nil
}

func TestWriteToReturnsDestinationError(t *testing.T) {
	destinationErr := errors.New("destination failed")
	tests := []struct {
		name   string
		writer io.Writer
		want   error
	}{
		{name: "destination error", writer: failingDestinationWriter{err: destinationErr}, want: destinationErr},
		{name: "short write", writer: shortDestinationWriter{}, want: io.ErrShortWrite},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pdf := GoPdf{}
			pdf.Start(Config{PageSize: *PageSizeA4})
			pdf.AddPage()

			if _, err := pdf.WriteTo(tt.writer); !errors.Is(err, tt.want) {
				t.Fatalf("WriteTo error = %v, want %v", err, tt.want)
			}
		})
	}
}
