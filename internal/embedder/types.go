package embedder

import "io"

type Embedder struct {
	src io.ReadSeeker
	dst io.Writer

	bitDepth int
	obfType  ObfuscationType
}

type ObfuscationType int

const (
	ObfuscationNone ObfuscationType = iota
	ObfuscationNonLinear
	ObfuscationSpiral
)

func ObfuscationTypeNone(e *Embedder) {
	e.obfType = ObfuscationNone
}

func ObfuscationTypeNonLinear(e *Embedder) {
	e.obfType = ObfuscationNonLinear
}
func ObfuscationTypeSpiral(e *Embedder) {
	e.obfType = ObfuscationSpiral
}

func BitDepth(depth int) func(e *Embedder) {
	if depth < 0 || depth > 7 {
		panic("invalid bit depth provided")
	}

	return func(e *Embedder) {
		e.bitDepth = depth
	}
}

type Option func(*Embedder)

func New(src io.ReadSeeker, carrier io.Writer, opts ...Option) *Embedder {
	e := &Embedder{}
	for _, o := range opts {
		o(e)
	}

	return e
}
