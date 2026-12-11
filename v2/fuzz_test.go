package listing_test

import (
	"iter"
	"slices"
	"testing"
)

func FuzzV2ListingProperties(f *testing.F) {
	seeds := []struct {
		n       uint8
		k       int8
		mode    uint8
		breakAt uint8
		raw     []byte
	}{
		{0, -1, 0, 0, nil},
		{0, 0, 0, 1, []byte{}},
		{0, 0, 2, 1, []byte{}},
		{0, 1, 1, 2, []byte{}},
		{0, 1, 3, 2, []byte{}},
		{1, 1, 0, 1, []byte{9}},
		{3, 0, 2, 0, []byte{1, 1, 2}},
		{5, 3, 0, 2, []byte{10, 20, 10, 30, 20}},
		{5, 3, 1, 5, []byte{4, 4, 4, 4, 4}},
		{5, 3, 2, 4, []byte{3, 1, 3, 2, 1}},
		{5, 3, 3, 7, []byte{1, 2, 1, 2, 3}},
		{20, 10, 0, 15, []byte{1, 2, 3}},
		{30, 15, 2, 20, []byte{5, 6, 7, 8}},
	}
	for _, s := range seeds {
		f.Add(s.n, s.k, s.mode, s.breakAt, s.raw)
	}

	const fuzzExhaustiveLimit = 2000

	f.Fuzz(func(t *testing.T, nRaw uint8, kRaw int8, modeRaw uint8, breakRaw uint8, raw []byte) {
		n := int(nRaw % 40)
		k := ((int(kRaw)%25)+25)%25 - 2
		mode := int(modeRaw % 4)
		breakAt := int(breakRaw % 40)

		indices := makeIndices(n)
		seq := runV2Mode(mode, indices, k)

		_, smallEnough := cappedV2Count(mode, n, k, fuzzExhaustiveLimit)
		if !smallEnough {
			limit := breakAt + 1
			prefix := assertSeqPrefixContract(t, seq, limit)
			assertV2ElementConstraints(t, mode, n, k, prefix)
			return
		}

		got := slices.Collect(seq)
		want := refV2Run(mode, n, k)
		assertMatrixEqual(t, got, want)
		assertV2ElementConstraints(t, mode, n, k, got)

		// Break contract at fuzzed position for both yield and iter.Pull.
		yieldPrefix := collectYieldPrefixWithContract(t, seq, breakAt)
		wantPrefixLen := min(breakAt, len(got))
		assertMatrixEqual(t, yieldPrefix, got[:wantPrefixLen])

		next, stop := iter.Pull(seq)
		defer stop()
		var pullPrefix [][]int
		for range breakAt {
			v, ok := next()
			if !ok {
				break
			}
			pullPrefix = append(pullPrefix, v)
		}
		stop()
		if v, ok := next(); ok {
			t.Fatalf("stopped Pull yielded (%v, true), want ok=false", v)
		}
		assertMatrixEqual(t, pullPrefix, got[:wantPrefixLen])

		// Mapping naturality on duplicate-rich slice derived from raw bytes.
		if n > 0 {
			dupItems := make([]int, n)
			for i := range n {
				if len(raw) > 0 {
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
			gotDup := slices.Collect(runV2Mode(mode, dupItems, k))
			assertMatrixEqual(t, gotDup, wantMapped)
		}
	})
}
