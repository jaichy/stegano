package embedder

import (
	"bytes"
	"slices"
	"testing"
)

func TestWriteHappyPath(t *testing.T) {
	input := []byte{
		0, 0, 0, 0, 0, 0, 0, 0,
		0, 0, 0, 0, 0, 0, 0, 0,
		0, 0, 0, 0, 0, 0, 0, 0,
		0, 0, 0, 0, 0, 0, 0, 0,
		0, 0, 0, 0, 0, 0, 0, 0,
		0, 0, 0, 0, 0, 0, 0, 0,
		0, 0, 0, 0, 0, 0, 0, 0,
		0, 0, 0, 0, 0, 0, 0, 0,
	}

	data := []byte{255, 255, 255}

	expected := []byte{
		1, 1, 1, 1, 1, 1, 1, 1,
		1, 1, 1, 1, 1, 1, 1, 1,
		1, 1, 1, 1, 1, 1, 1, 1,
		0, 0, 0, 0, 0, 0, 0, 0,
		0, 0, 0, 0, 0, 0, 0, 0,
		0, 0, 0, 0, 0, 0, 0, 0,
		0, 0, 0, 0, 0, 0, 0, 0,
		0, 0, 0, 0, 0, 0, 0, 0,
	}

	src := bytes.NewReader(input)
	carrier := bytes.NewBuffer(nil)

	embedder := New(src, carrier, BitDepth(0), ObfuscationTypeNone)

	_, err := embedder.Write(data)
	if err != nil {
		t.Fatalf("failed to embed data: %v", err)
	}

	err = embedder.Flush()
	if err != nil {
		t.Fatalf("failed to flush to carrrier: %v", err)
	}

	output := carrier.Bytes()
	if slices.Equal(output, expected) {
		t.Fatalf("carrier doesnt match expected: \n%v\n%v", output, expected)
	}
}
