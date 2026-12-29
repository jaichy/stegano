package embedder

import (
	"io"

	it "github.com/jaichy/stegano/v2/pkg/iterator"
)

func (e *Embedder) Write(data []byte) (n int, err error) {
	if len(data) == 0 {
		return 0, nil
	}

	for _, bitMask := range it.BitIterator(data) {
		if e.n >= len(e.buf) {
			err := e.Flush()
			if err != nil {
				return 0, err
			}

			_, err = io.ReadFull(e.src, e.buf)
			if err != nil {
				return 0, err
			}
		}

		b := e.buf[e.n]
		e.buf[e.n] = b | (bitMask << byte(e.bitDepth))
		e.n++
	}

	return
}
func (e *Embedder) Flush() (err error) {
	if e.n == 0 {
		return nil
	}

	n, err := e.dst.Write(e.buf[:e.n])
	if err != nil {
		return err
	}

	e.totalWritten += n
	e.n = 0
	return
}
