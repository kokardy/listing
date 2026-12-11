//go:build !race

package listing_test

import (
	"fmt"
	"iter"
	"testing"

	"github.com/kokardy/listing/v2"
)

var allocSink int

func makeAllocItems(n int) []int {
	items := make([]int, n)
	for i := range items {
		items[i] = i
	}
	return items
}

func TestV2Allocs(t *testing.T) {
	funcs := []struct {
		name      string
		withRep   bool
		fn        func([]int, int) iter.Seq[[]int]
		fullN     int
		fullK     int
		fullCount int
	}{
		{
			name:      "Combinations",
			withRep:   false,
			fn:        listing.Combinations[[]int, int],
			fullN:     10,
			fullK:     4,
			fullCount: 210,
		},
		{
			name:      "CombinationsWithReplacement",
			withRep:   true,
			fn:        listing.CombinationsWithReplacement[[]int, int],
			fullN:     6,
			fullK:     4,
			fullCount: 126,
		},
		{
			name:      "Permutations",
			withRep:   false,
			fn:        listing.Permutations[[]int, int],
			fullN:     6,
			fullK:     3,
			fullCount: 120,
		},
		{
			name:      "PermutationsWithReplacement",
			withRep:   true,
			fn:        listing.PermutationsWithReplacement[[]int, int],
			fullN:     4,
			fullK:     3,
			fullCount: 64,
		},
	}

	items3 := makeAllocItems(3)
	items50 := makeAllocItems(50)
	emptyItems := []int{}

	for _, f := range funcs {
		// 1. Zero-element boundary cases.
		emptyCases := []struct {
			label string
			items []int
			k     int
		}{
			{label: "k_neg1", items: items3, k: -1},
			{label: "empty_k_1", items: emptyItems, k: 1},
		}
		if !f.withRep {
			emptyCases = append(emptyCases, struct {
				label string
				items []int
				k     int
			}{label: "k_gt_n", items: items3, k: 4})
		}

		for _, ec := range emptyCases {
			t.Run(fmt.Sprintf("%s/Empty_%s", f.name, ec.label), func(t *testing.T) {
				allocs := testing.AllocsPerRun(20, func() {
					count := 0
					for v := range f.fn(ec.items, ec.k) {
						allocSink += len(v)
						count++
					}
					if count != 0 {
						t.Fatalf("got %d items, want 0", count)
					}
				})
				if allocs > 4 {
					t.Fatalf("allocs = %.1f, want <= 4", allocs)
				}
			})
		}

		// 2. k=0 single empty slice case.
		t.Run(f.name+"/SingleEmpty_k0", func(t *testing.T) {
			allocs := testing.AllocsPerRun(20, func() {
				count := 0
				for v := range f.fn(items3, 0) {
					allocSink += len(v)
					count++
				}
				if count != 1 {
					t.Fatalf("got %d items, want 1", count)
				}
			})
			if allocs > 6 {
				t.Fatalf("allocs = %.1f, want <= 6", allocs)
			}
		})

		// 3. Full iteration linear allocation budget (at most 1 alloc per element + 12 overhead).
		fullItems := makeAllocItems(f.fullN)
		t.Run(f.name+"/FullIteration", func(t *testing.T) {
			allocs := testing.AllocsPerRun(20, func() {
				count := 0
				for v := range f.fn(fullItems, f.fullK) {
					allocSink += v[0]
					count++
				}
				if count != f.fullCount {
					t.Fatalf("got %d items, want %d", count, f.fullCount)
				}
			})
			limit := float64(f.fullCount + 12)
			if allocs > limit {
				t.Fatalf("allocs = %.1f, want <= %.1f", allocs, limit)
			}
		})

		// 4. Large input early break (lazy generation guarantee).
		t.Run(f.name+"/LargeEarlyBreak10", func(t *testing.T) {
			allocs := testing.AllocsPerRun(20, func() {
				count := 0
				for v := range f.fn(items50, 10) {
					allocSink += v[0]
					count++
					if count == 10 {
						break
					}
				}
				if count != 10 {
					t.Fatalf("got %d items, want 10", count)
				}
			})
			if allocs > 22 {
				t.Fatalf("allocs = %.1f, want <= 22 (lazy generation regression)", allocs)
			}
		})

		// 5. Large input iter.Pull early stop (lazy generation guarantee).
		t.Run(f.name+"/LargePullStop5", func(t *testing.T) {
			allocs := testing.AllocsPerRun(20, func() {
				next, stop := iter.Pull(f.fn(items50, 10))
				count := 0
				for range 5 {
					v, ok := next()
					if !ok {
						t.Fatal("Pull ended early")
					}
					allocSink += v[0]
					count++
				}
				stop()
				if count != 5 {
					t.Fatalf("got %d items, want 5", count)
				}
			})
			if allocs > 29 {
				t.Fatalf("allocs = %.1f, want <= 29 (Pull lazy generation regression)", allocs)
			}
		})
	}
}
