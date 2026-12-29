package embedder

import (
	"bytes"
	"slices"
	"testing"
)

func TestWriteHappyPath(t *testing.T) {
	tests := []struct {
		name                string
		input, output, data []byte
		flags               []Option
	}{
		{
			name: "sequential happy path",
			input: []byte{
				0, 0, 0, 0, 0, 0, 0, 0,
			},
			output: []byte{
				0b00000001, 0b00000001, 0b00000001, 0b00000001, 0b00000001, 0b00000001, 0b00000001, 0b00000001,
			},
			data:  []byte{0b11111111},
			flags: []Option{BitDepth(0), ObfuscationTypeNone, BufSize(1)},
		},
		{
			name: "empty happy path",
			input: []byte{
				0, 0, 0, 0, 0, 0, 0, 0,
			},
			output: []byte{},
			flags: []Option{BitDepth(0), ObfuscationTypeNone, BufSize(1)},
		},
	}

	for _, tst := range tests {
		t.Run(tst.name, func(t *testing.T) {
			src := bytes.NewReader(tst.input)
			carrier := bytes.NewBuffer(make([]byte, 0, 1024))

			embedder := New(src, carrier, tst.flags...)

			_, err := embedder.Write(tst.data)
			if err != nil {
				t.Fatalf("failed to embed data: %v", err)
			}

			err = embedder.Flush()
			if err != nil {
				t.Fatalf("failed to flush to carrrier: %v", err)
			}

			output := carrier.Bytes()
			if !slices.Equal(output, tst.output) {
				t.Fatalf("carrier doesnt match expected: \n%v\n%v", output, tst.output)
			}

		})
	}

}
