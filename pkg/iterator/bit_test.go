package iterator

import "testing"

func TestBitIterator(t *testing.T) {
	tests := []struct {
		name     string
		data     []byte
		expected []byte
	}{
		{
			name:     "mixed bits",
			data:     []byte{0b01010101, 0b01011111},
			expected: []byte{0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 1, 1, 1, 1},
		},
		{
			name:     "all zeros",
			data:     []byte{0x00, 0x00},
			expected: []byte{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
		},
		{
			name:     "all ones",
			data:     []byte{0xff, 0xff},
			expected: []byte{1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			count := 0
			for i, got := range BitIterator(tt.data) {
				if i >= len(tt.expected) {
					t.Errorf("unexpected bit at index %d: got %d", i, got)
					continue
				}
				if want := tt.expected[i]; want != got {
					t.Errorf("bit at index %d: want %d, got %d", i, want, got)
				}
				count++
			}
			if count != len(tt.expected) {
				t.Errorf("got %d bits, want %d", count, len(tt.expected))
			}
		})
	}
}
