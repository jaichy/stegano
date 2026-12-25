package main

import (
	"io"
)

type ImageReader interface{}
type obfuscationTechnique uint8

const (
	obfuscationNone = iota
	obfuscationSpiral
	obfuscationNonLinear
)

type EmbedOption struct {
	bitDepth             uint8
	obfuscationTechnique obfuscationTechnique
}

// instead of imageReader we could just use a io.ReadSeekCloser
type Embedder[C, S ImageReader] struct {
	source  S
	carrier C
	written int
	// options
}

func (e Embedder[C, S]) Embed[D io.Reader](data D) (n int, err error) {
	// io.ReadSeekCloser
	return
}
