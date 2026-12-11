//go:build go1.18

package listing

import "testing"

func FuzzV1ListingProperties(f *testing.F) {
	seeds := []struct {
		n    uint8
		k    int8
		buf  int8
		mode uint8
		raw  []byte
	}{
		{0, -1, 0, 0, nil},
		{0, 0, -1, 0, []byte{}},
		{0, 0, 0, 2, []byte{}},
		{0, 1, 1, 1, []byte{}},
		{0, 1, 1, 3, []byte{}},
		{1, 1, 0, 0, []byte{7}},
		{3, 0, 2, 2, []byte{1, 1, 2}},
		{4, 2, -2, 0, []byte{10, 20, 10, 30}},
		{4, 3, 5, 1, []byte{5, 5, 5, 5}},
		{4, 3, 3, 2, []byte{3, 1, 3, 2}},
		{4, 3, 0, 3, []byte{1, 2, 1, 2}},
		{5, 6, 4, 0, []byte{1, 2, 3, 4, 5}},
	}
	for _, s := range seeds {
		f.Add(s.n, s.k, s.buf, s.mode, s.raw)
	}

	f.Fuzz(func(t *testing.T, nRaw uint8, kRaw int8, bufRaw int8, modeRaw uint8, raw []byte) {
		n := int(nRaw % 7)
		k := ((int(kRaw)%11)+11)%11 - 2
		buf := ((int(bufRaw)%10)+10)%10 - 2
		mode := int(modeRaw % 4)

		if _, ok := cappedV1Count(mode, n, k, v1MaxExhaustiveCount); !ok {
			return
		}

		indices := makeIndexReplacer(n)
		got := collectInts(runV1Mode(mode, indices, k, buf))
		assertV1IndexProperties(t, mode, n, k, got)

		if buf != 0 {
			gotZeroBuf := collectInts(runV1Mode(mode, indices, k, 0))
			assertIntMatrixEqual(t, got, gotZeroBuf)
		}

		if n > 0 {
			dupItems := make(IntReplacer, n)
			for i := 0; i < n; i++ {
				if len(raw) > 0 {
					// Keep small value domain to exercise duplicates frequently.
					dupItems[i] = int(raw[i%len(raw)] % 4)
				} else {
					dupItems[i] = i % 2
				}
			}
			wantMapped := make([][]int, len(got))
			for i, row := range got {
				mapped := make([]int, len(row))
				for j, pos := range row {
					mapped[j] = dupItems[pos]
				}
				wantMapped[i] = mapped
			}
			gotDup := collectInts(runV1Mode(mode, dupItems, k, buf))
			assertIntMatrixEqual(t, gotDup, wantMapped)
		}
	})
}
