package listing_test

import (
	"cmp"
	"fmt"
	"iter"
	"slices"
	"sync"
	"testing"

	"github.com/kokardy/listing/v2"
)

const v2MaxExhaustiveCount = 5000

func cappedMul(a, b, limit int) (int, bool) {
	if a == 0 || b == 0 {
		return 0, true
	}
	if a > limit/b {
		return 0, false
	}
	return a * b, true
}

func cappedCombCount(n, k, limit int) (int, bool) {
	if n < 0 || k < 0 || k > n {
		return 0, true
	}
	if k == 0 || k == n {
		return 1, 1 <= limit
	}
	if k > n-k {
		k = n - k
	}
	res := 1
	for i := range k {
		num := uint64(res) * uint64(n-i) / uint64(i+1)
		if num > uint64(limit) {
			return 0, false
		}
		res = int(num)
	}
	return res, true
}

func cappedCombRepCount(n, k, limit int) (int, bool) {
	if n < 0 || k < 0 {
		return 0, true
	}
	if k == 0 {
		return 1, 1 <= limit
	}
	if n == 0 {
		return 0, true
	}
	return cappedCombCount(n+k-1, k, limit)
}

func cappedPermCount(n, k, limit int) (int, bool) {
	if n < 0 || k < 0 || k > n {
		return 0, true
	}
	res := 1
	for i := range k {
		var ok bool
		res, ok = cappedMul(res, n-i, limit)
		if !ok {
			return 0, false
		}
	}
	return res, true
}

func cappedPermRepCount(n, k, limit int) (int, bool) {
	if n < 0 || k < 0 {
		return 0, true
	}
	if k == 0 {
		return 1, 1 <= limit
	}
	if n == 0 {
		return 0, true
	}
	res := 1
	for range k {
		var ok bool
		res, ok = cappedMul(res, n, limit)
		if !ok {
			return 0, false
		}
	}
	return res, true
}

func cappedV2Count(mode, n, k, limit int) (int, bool) {
	switch mode {
	case 0:
		return cappedCombCount(n, k, limit)
	case 1:
		return cappedCombRepCount(n, k, limit)
	case 2:
		return cappedPermCount(n, k, limit)
	case 3:
		return cappedPermRepCount(n, k, limit)
	default:
		return 0, false
	}
}

func refCombinations(n, k int) [][]int {
	if k < 0 || k > n {
		return nil
	}
	if k == 0 {
		return [][]int{{}}
	}
	var out [][]int
	cur := make([]int, k)
	var dfs func(start, depth int)
	dfs = func(start, depth int) {
		if depth == k {
			out = append(out, slices.Clone(cur))
			return
		}
		for i := start; i <= n-(k-depth); i++ {
			cur[depth] = i
			dfs(i+1, depth+1)
		}
	}
	dfs(0, 0)
	return out
}

func refCombinationsWithReplacement(n, k int) [][]int {
	if k < 0 {
		return nil
	}
	if k == 0 {
		return [][]int{{}}
	}
	if n == 0 {
		return nil
	}
	var out [][]int
	cur := make([]int, k)
	var dfs func(start, depth int)
	dfs = func(start, depth int) {
		if depth == k {
			out = append(out, slices.Clone(cur))
			return
		}
		for i := start; i < n; i++ {
			cur[depth] = i
			dfs(i, depth+1)
		}
	}
	dfs(0, 0)
	return out
}

func refPermutations(n, k int) [][]int {
	if k < 0 || k > n {
		return nil
	}
	if k == 0 {
		return [][]int{{}}
	}
	var out [][]int
	used := make([]bool, n)
	cur := make([]int, k)
	var dfs func(depth int)
	dfs = func(depth int) {
		if depth == k {
			out = append(out, slices.Clone(cur))
			return
		}
		for i := range n {
			if used[i] {
				continue
			}
			used[i] = true
			cur[depth] = i
			dfs(depth + 1)
			used[i] = false
		}
	}
	dfs(0)
	return out
}

func refPermutationsWithReplacement(n, k int) [][]int {
	if k < 0 {
		return nil
	}
	if k == 0 {
		return [][]int{{}}
	}
	if n == 0 {
		return nil
	}
	var out [][]int
	cur := make([]int, k)
	var dfs func(depth int)
	dfs = func(depth int) {
		if depth == k {
			out = append(out, slices.Clone(cur))
			return
		}
		for i := range n {
			cur[depth] = i
			dfs(depth + 1)
		}
	}
	dfs(0)
	return out
}

func refV2Run(mode, n, k int) [][]int {
	switch mode {
	case 0:
		return refCombinations(n, k)
	case 1:
		return refCombinationsWithReplacement(n, k)
	case 2:
		return refPermutations(n, k)
	case 3:
		return refPermutationsWithReplacement(n, k)
	default:
		return nil
	}
}

func runV2Mode[S ~[]E, E any](mode int, items S, k int) iter.Seq[S] {
	switch mode {
	case 0:
		return listing.Combinations(items, k)
	case 1:
		return listing.CombinationsWithReplacement(items, k)
	case 2:
		return listing.Permutations(items, k)
	case 3:
		return listing.PermutationsWithReplacement(items, k)
	default:
		return nil
	}
}

func v2ModeName(mode int) string {
	switch mode {
	case 0:
		return "Combinations"
	case 1:
		return "CombinationsWithReplacement"
	case 2:
		return "Permutations"
	case 3:
		return "PermutationsWithReplacement"
	default:
		return fmt.Sprintf("mode(%d)", mode)
	}
}

func makeIndices(n int) []int {
	idx := make([]int, n)
	for i := range idx {
		idx[i] = i
	}
	return idx
}

func assertMatrixEqual[S ~[]E, E comparable](t *testing.T, got, want []S) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("len mismatch: got %d (%v), want %d (%v)", len(got), got, len(want), want)
	}
	for i := range want {
		if !slices.Equal(got[i], want[i]) {
			t.Fatalf("element %d mismatch: got %v, want %v", i, got[i], want[i])
		}
	}
}

func assertStrictLexOrderAny[S ~[]E, E cmp.Ordered](t *testing.T, seq []S) {
	t.Helper()
	for i := 1; i < len(seq); i++ {
		if slices.Compare(seq[i-1], seq[i]) >= 0 {
			t.Fatalf("not strictly lexicographical at index %d: %v >= %v", i, seq[i-1], seq[i])
		}
	}
}

func assertV2ElementConstraints(t *testing.T, mode, n, k int, seq [][]int) {
	t.Helper()
	for idx, elem := range seq {
		if elem == nil {
			t.Fatalf("%s(n=%d, k=%d) item %d is nil, want non-nil slice", v2ModeName(mode), n, k, idx)
		}
		if len(elem) != k {
			t.Fatalf("%s(n=%d, k=%d) item %d len=%d, want %d", v2ModeName(mode), n, k, idx, len(elem), k)
		}
		for _, v := range elem {
			if v < 0 || v >= n {
				t.Fatalf("%s(n=%d, k=%d) item %d value %d out of [0, %d)", v2ModeName(mode), n, k, idx, v, n)
			}
		}
		switch mode {
		case 0:
			for i := 1; i < len(elem); i++ {
				if elem[i-1] >= elem[i] {
					t.Fatalf("Combinations item %d not strictly increasing: %v", idx, elem)
				}
			}
		case 1:
			for i := 1; i < len(elem); i++ {
				if elem[i-1] > elem[i] {
					t.Fatalf("CombinationsWithReplacement item %d not non-decreasing: %v", idx, elem)
				}
			}
		case 2:
			seen := make(map[int]struct{}, len(elem))
			for _, v := range elem {
				if _, dup := seen[v]; dup {
					t.Fatalf("Permutations item %d contains duplicate %d: %v", idx, v, elem)
				}
				seen[v] = struct{}{}
			}
		}
	}
	assertStrictLexOrderAny(t, seq)
}

func assertV2IndexProperties(t *testing.T, mode, n, k int, got [][]int) {
	t.Helper()

	wantCount, ok := cappedV2Count(mode, n, k, v2MaxExhaustiveCount)
	if !ok {
		t.Fatalf("count exceeded limit for %s(n=%d, k=%d)", v2ModeName(mode), n, k)
	}
	if len(got) != wantCount {
		t.Fatalf("%s(n=%d, k=%d): got %d items, want %d", v2ModeName(mode), n, k, len(got), wantCount)
	}

	want := refV2Run(mode, n, k)
	assertMatrixEqual(t, got, want)
	assertV2ElementConstraints(t, mode, n, k, got)
}

func collectYieldPrefixWithContract[S ~[]E, E any](t *testing.T, seq iter.Seq[S], breakAt int) []S {
	t.Helper()
	var got []S
	stopped := false
	seq(func(v S) bool {
		if stopped {
			t.Fatalf("iterator called yield after returning false (breakAt=%d)", breakAt)
		}
		if v == nil {
			t.Fatal("iterator yielded nil slice")
		}
		if len(got) >= breakAt {
			stopped = true
			return false
		}
		got = append(got, v)
		if len(got) >= breakAt {
			stopped = true
			return false
		}
		return true
	})
	return got
}

func assertSeqContract[S ~[]E, E comparable](t *testing.T, seq iter.Seq[S], want []S, mutate func(S)) {
	t.Helper()

	// 1. Full collection equality and non-nil elements.
	collected := slices.Collect(seq)
	for i, elem := range collected {
		if elem == nil {
			t.Fatalf("element %d is nil", i)
		}
	}
	assertMatrixEqual(t, collected, want)

	// 2. Yield stop contract across representative break points.
	breakPoints := []int{0, 1, len(want) / 2, len(want)}
	for _, bp := range breakPoints {
		prefix := collectYieldPrefixWithContract(t, seq, bp)
		wantPrefixLen := min(bp, len(want))
		assertMatrixEqual(t, prefix, want[:wantPrefixLen])
	}

	// 3. iter.Pull contracts: immediate stop, mid-stream stop, and post-exhaustion next.
	{
		next, stop := iter.Pull(seq)
		stop()
		if v, ok := next(); ok {
			t.Fatalf("immediate stop Pull yielded (%v, true), want ok=false", v)
		}
	}
	{
		next, stop := iter.Pull(seq)
		defer stop()
		pullLimit := min(2, len(want))
		var pulled []S
		for range pullLimit {
			v, ok := next()
			if !ok {
				t.Fatalf("Pull ended early at %d/%d", len(pulled), pullLimit)
			}
			pulled = append(pulled, v)
		}
		stop()
		if v, ok := next(); ok {
			t.Fatalf("stopped Pull yielded (%v, true), want ok=false", v)
		}
		assertMatrixEqual(t, pulled, want[:pullLimit])
	}
	{
		next, stop := iter.Pull(seq)
		defer stop()
		var full []S
		for {
			v, ok := next()
			if !ok {
				break
			}
			full = append(full, v)
		}
		assertMatrixEqual(t, full, want)
		if v, ok := next(); ok {
			t.Fatalf("exhausted Pull yielded (%v, true), want ok=false", v)
		}
	}

	// 4. Slice independence under caller mutation.
	if mutate != nil && len(collected) > 0 {
		for _, elem := range collected {
			mutate(elem)
		}
		var seen []S
		for elem := range seq {
			seen = append(seen, slices.Clone(elem))
			mutate(elem)
		}
		assertMatrixEqual(t, seen, want)
		assertMatrixEqual(t, slices.Collect(seq), want)
	}

	// 5. Concurrent reuse safety.
	const workers = 4
	results := make([][]S, workers)
	var wg sync.WaitGroup
	wg.Add(workers)
	for w := range workers {
		go func(idx int) {
			defer wg.Done()
			results[idx] = slices.Collect(seq)
		}(w)
	}
	wg.Wait()
	for w := range workers {
		assertMatrixEqual(t, results[w], want)
	}
}

func assertSeqPrefixContract[S ~[]E, E comparable](t *testing.T, seq iter.Seq[S], limit int) []S {
	t.Helper()

	yieldPrefix := collectYieldPrefixWithContract(t, seq, limit)

	next, stop := iter.Pull(seq)
	defer stop()
	var pullPrefix []S
	for range limit {
		v, ok := next()
		if !ok {
			break
		}
		if v == nil {
			t.Fatal("Pull yielded nil slice")
		}
		pullPrefix = append(pullPrefix, v)
	}
	stop()
	if v, ok := next(); ok {
		t.Fatalf("stopped Pull yielded (%v, true), want ok=false", v)
	}

	assertMatrixEqual(t, yieldPrefix, pullPrefix)
	return yieldPrefix
}

func TestV2ExhaustiveOracleAndProperties(t *testing.T) {
	t.Parallel()

	for mode := range 4 {
		t.Run(v2ModeName(mode), func(t *testing.T) {
			t.Parallel()
			for n := 0; n <= 7; n++ {
				items := makeIndices(n)
				for k := -2; k <= 7; k++ {
					if _, ok := cappedV2Count(mode, n, k, v2MaxExhaustiveCount); !ok {
						continue
					}
					got := slices.Collect(runV2Mode(mode, items, k))
					assertV2IndexProperties(t, mode, n, k, got)
				}
			}
		})
	}
}

func TestV2AlgebraicRelations(t *testing.T) {
	t.Parallel()

	for n := 0; n <= 6; n++ {
		items := makeIndices(n)
		for k := 0; k <= 5; k++ {
			if _, ok := cappedV2Count(3, n, k, v2MaxExhaustiveCount); !ok {
				continue
			}

			comb := slices.Collect(listing.Combinations(items, k))
			combRep := slices.Collect(listing.CombinationsWithReplacement(items, k))
			perm := slices.Collect(listing.Permutations(items, k))
			permRep := slices.Collect(listing.PermutationsWithReplacement(items, k))

			// Inclusion: Comb ⊆ CombRep ⊆ PermRep and Comb ⊆ Perm ⊆ PermRep.
			combRepSet := make(map[string]struct{}, len(combRep))
			for _, v := range combRep {
				combRepSet[fmt.Sprint(v)] = struct{}{}
			}
			permRepSet := make(map[string]struct{}, len(permRep))
			for _, v := range permRep {
				permRepSet[fmt.Sprint(v)] = struct{}{}
			}
			for _, v := range comb {
				if _, ok := combRepSet[fmt.Sprint(v)]; !ok {
					t.Fatalf("n=%d k=%d: comb element %v missing from combRep", n, k, v)
				}
			}
			for _, v := range combRep {
				if _, ok := permRepSet[fmt.Sprint(v)]; !ok {
					t.Fatalf("n=%d k=%d: combRep element %v missing from permRep", n, k, v)
				}
			}
			permSet := make(map[string]struct{}, len(perm))
			for _, v := range perm {
				key := fmt.Sprint(v)
				permSet[key] = struct{}{}
				if _, ok := permRepSet[key]; !ok {
					t.Fatalf("n=%d k=%d: perm element %v missing from permRep", n, k, v)
				}
			}
			for _, v := range comb {
				if _, ok := permSet[fmt.Sprint(v)]; !ok {
					t.Fatalf("n=%d k=%d: comb element %v missing from perm", n, k, v)
				}
			}

			// Decomposition: expanding Permutations(c, k) for each c in Combinations(items, k)
			// and sorting lexicographically equals Permutations(items, k).
			var expanded [][]int
			for _, c := range comb {
				expanded = append(expanded, slices.Collect(listing.Permutations(c, k))...)
			}
			slices.SortFunc(expanded, slices.Compare)
			assertMatrixEqual(t, expanded, perm)

			// Pascal's identity: C(items, k) == [items[0]+c for C(items[1:], k-1)] ++ C(items[1:], k).
			if n >= 1 && k >= 1 && k <= n {
				rest := items[1:]
				var pascal [][]int
				for _, c := range slices.Collect(listing.Combinations(rest, k-1)) {
					pascal = append(pascal, append([]int{items[0]}, c...))
				}
				pascal = append(pascal, slices.Collect(listing.Combinations(rest, k))...)
				assertMatrixEqual(t, comb, pascal)
			}

			// Replacement combination recurrence:
			// H(items, k) == [items[0]+c for H(items, k-1)] ++ H(items[1:], k).
			if n >= 1 && k >= 1 {
				rest := items[1:]
				var rec [][]int
				for _, c := range slices.Collect(listing.CombinationsWithReplacement(items, k-1)) {
					rec = append(rec, append([]int{items[0]}, c...))
				}
				rec = append(rec, slices.Collect(listing.CombinationsWithReplacement(rest, k))...)
				assertMatrixEqual(t, combRep, rec)
			}
		}
	}
}

func assertDuplicateNaturality[S ~[]E, E comparable](t *testing.T, items S) {
	t.Helper()
	indices := makeIndices(len(items))
	for mode := range 4 {
		for k := -1; k <= 4; k++ {
			if _, ok := cappedV2Count(mode, len(items), k, v2MaxExhaustiveCount); !ok {
				continue
			}
			idxOut := slices.Collect(runV2Mode(mode, indices, k))
			want := make([]S, len(idxOut))
			for i, row := range idxOut {
				mapped := make(S, len(row))
				for j, pos := range row {
					mapped[j] = items[pos]
				}
				want[i] = mapped
			}
			got := slices.Collect(runV2Mode(mode, items, k))
			assertMatrixEqual(t, got, want)
		}
	}
}

func TestV2DuplicateItemsNaturality(t *testing.T) {
	t.Parallel()

	type tag struct {
		ID   int
		Name string
	}
	type tagSlice []tag

	t.Run("all_equal_ints", func(t *testing.T) {
		t.Parallel()
		assertDuplicateNaturality(t, []int{1, 1, 1})
	})
	t.Run("mixed_ints", func(t *testing.T) {
		t.Parallel()
		assertDuplicateNaturality(t, []int{2, 1, 2, 1})
	})
	t.Run("strings", func(t *testing.T) {
		t.Parallel()
		assertDuplicateNaturality(t, []string{"b", "a", "b"})
	})
	t.Run("named_struct_slice", func(t *testing.T) {
		t.Parallel()
		assertDuplicateNaturality(t, tagSlice{
			{ID: 1, Name: "dup"},
			{ID: 2, Name: "mid"},
			{ID: 1, Name: "dup"},
		})
	})
}

func TestV2SeqContract(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name  string
		items []int
		k     int
	}{
		{name: "empty_output_k_neg1", items: []int{1, 2, 3}, k: -1},
		{name: "single_empty_k_0", items: []int{1, 2, 3}, k: 0},
		{name: "single_elem_k_1", items: []int{1, 2, 3}, k: 1},
		{name: "normal_n4_k3", items: []int{10, 20, 30, 40}, k: 3},
		{name: "duplicates_n3_k2", items: []int{5, 1, 5}, k: 2},
	}

	mutateIntSlice := func(s []int) {
		for i := range s {
			s[i] = -999
		}
		_ = append(s, 777)
	}

	for mode := range 4 {
		for _, tc := range cases {
			t.Run(fmt.Sprintf("%s/%s", v2ModeName(mode), tc.name), func(t *testing.T) {
				t.Parallel()
				idxWant := refV2Run(mode, len(tc.items), tc.k)
				want := make([][]int, len(idxWant))
				for i, row := range idxWant {
					mapped := make([]int, len(row))
					for j, pos := range row {
						mapped[j] = tc.items[pos]
					}
					want[i] = mapped
				}
				seq := runV2Mode(mode, tc.items, tc.k)
				assertSeqContract(t, seq, want, mutateIntSlice)
			})
		}
	}
}

func TestV2LargeInputPrefix(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		n    int
		k    int
	}{
		{name: "n50_k20", n: 50, k: 20},
		{name: "n100_k10", n: 100, k: 10},
		{name: "n30_k15", n: 30, k: 15},
		{name: "n30_k30", n: 30, k: 30},
	}

	const prefixLimit = 100
	for mode := range 4 {
		for _, tc := range cases {
			t.Run(fmt.Sprintf("%s/%s", v2ModeName(mode), tc.name), func(t *testing.T) {
				t.Parallel()
				items := makeIndices(tc.n)
				wantLen := prefixLimit
				if exact, ok := cappedV2Count(mode, tc.n, tc.k, prefixLimit); ok {
					wantLen = exact
				}
				prefix := assertSeqPrefixContract(t, runV2Mode(mode, items, tc.k), prefixLimit)
				if len(prefix) != wantLen {
					t.Fatalf("got %d prefix items, want %d", len(prefix), wantLen)
				}
				assertV2ElementConstraints(t, mode, tc.n, tc.k, prefix)
			})
		}
	}
}
