package iterator

import "iter"

func BitIterator(d []byte) iter.Seq2[int, byte] {
	return func(yield func(int, byte) bool) {
		l := len(d) * 8
		di := 0
		rel := 0

		for i := range l {
			if i&7 == 0 && i != 0 {
				rel = 0
				di++
			}

			b := (d[di] >> (7 - rel)) & 1

			if !yield(i, b) {
				return
			}

			rel++
		}
	}
}
