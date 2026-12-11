package listing_test

import (
	"iter"
	"runtime"
	"testing"

	"github.com/kokardy/listing/v2"
)

func TestV2NoGoroutineLeak(t *testing.T) {
	funcs := []struct {
		name string
		fn   func([]int, int) iter.Seq[[]int]
	}{
		{name: "Combinations", fn: listing.Combinations[[]int, int]},
		{name: "CombinationsWithReplacement", fn: listing.CombinationsWithReplacement[[]int, int]},
		{name: "Permutations", fn: listing.Permutations[[]int, int]},
		{name: "PermutationsWithReplacement", fn: listing.PermutationsWithReplacement[[]int, int]},
	}

	largeItems := make([]int, 40)
	for i := range largeItems {
		largeItems[i] = i
	}
	smallItems := []int{1, 2, 3, 4}

	// Warm up runtime and stabilize baseline goroutine count.
	runtime.GC()
	runtime.Gosched()
	before := runtime.NumGoroutine()

	const iterations = 50
	sink := 0

	for _, f := range funcs {
		for range iterations {
			// Early break on large input.
			count := 0
			for v := range f.fn(largeItems, 10) {
				sink += v[0]
				count++
				if count == 5 {
					break
				}
			}

			// Immediate Pull stop on large input.
			_, stopImmediate := iter.Pull(f.fn(largeItems, 10))
			stopImmediate()

			// Mid-stream Pull stop on large input.
			nextMid, stopMid := iter.Pull(f.fn(largeItems, 10))
			for range 5 {
				if v, ok := nextMid(); ok {
					sink += v[0]
				}
			}
			stopMid()

			// Full iteration on small input.
			for v := range f.fn(smallItems, 2) {
				sink += v[0]
			}
		}
	}
	_ = sink

	runtime.GC()
	runtime.Gosched()
	after := runtime.NumGoroutine()

	if after-before > 5 {
		t.Fatalf("goroutine leak detected: before=%d, after=%d (delta=%d)", before, after, after-before)
	}
}
