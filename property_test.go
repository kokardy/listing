package listing

import (
	"fmt"
	"reflect"
	"testing"
)

const v1MaxExhaustiveCount = 500

func cappedMul(a, b, limit int) (int, bool) {
	if a == 0 || b == 0 {
		return 0, true
	}
	if a > limit/b {
		return 0, false
	}
	return a * b, true
}

func cappedPow(n, k, limit int) (int, bool) {
	if k < 0 {
		return 0, true
	}
	if k == 0 {
		return 1, 1 <= limit
	}
	if n == 0 {
		return 0, true
	}
	res := 1
	for i := 0; i < k; i++ {
		var ok bool
		res, ok = cappedMul(res, n, limit)
		if !ok {
			return 0, false
		}
	}
	return res, true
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
	for i := 0; i < k; i++ {
		// Multiply carefully without overflowing int before dividing.
		// Using uint64 intermediate for small k is safe up to huge limits,
		// and we cap against limit after each step.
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
	for i := 0; i < k; i++ {
		var ok bool
		res, ok = cappedMul(res, n-i, limit)
		if !ok {
			return 0, false
		}
	}
	return res, true
}

func cappedV1Count(mode, n, k, limit int) (int, bool) {
	switch mode {
	case 0: // Combinations
		return cappedCombCount(n, k, limit)
	case 1: // CombinationsWithReplacement
		return cappedCombRepCount(n, k, limit)
	case 2: // Permutations (v1 yields 0 items when k <= 0)
		if k <= 0 {
			return 0, true
		}
		return cappedPermCount(n, k, limit)
	case 3: // PermutationsWithReplacement (v1 yields 0 items when k <= 0)
		if k <= 0 {
			return 0, true
		}
		return cappedPow(n, k, limit)
	default:
		return 0, false
	}
}

func refV1Combinations(n, k int) [][]int {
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
			cp := make([]int, k)
			copy(cp, cur)
			out = append(out, cp)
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

func refV1CombinationsWithReplacement(n, k int) [][]int {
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
			cp := make([]int, k)
			copy(cp, cur)
			out = append(out, cp)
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

func refAllPermutationsOfSlice(items []int) [][]int {
	k := len(items)
	if k == 0 {
		return nil
	}
	var out [][]int
	used := make([]bool, k)
	cur := make([]int, k)
	var dfs func(depth int)
	dfs = func(depth int) {
		if depth == k {
			cp := make([]int, k)
			copy(cp, cur)
			out = append(out, cp)
			return
		}
		for i := 0; i < k; i++ {
			if used[i] {
				continue
			}
			used[i] = true
			cur[depth] = items[i]
			dfs(depth + 1)
			used[i] = false
		}
	}
	dfs(0)
	return out
}

func refV1Permutations(n, k int) [][]int {
	if k <= 0 || k > n {
		return nil
	}
	if k == n {
		items := make([]int, n)
		for i := 0; i < n; i++ {
			items[i] = i
		}
		return refAllPermutationsOfSlice(items)
	}
	var out [][]int
	for _, comb := range refV1Combinations(n, k) {
		out = append(out, refAllPermutationsOfSlice(comb)...)
	}
	return out
}

func refV1PermutationsWithReplacement(n, k int) [][]int {
	if k <= 0 || n == 0 {
		return nil
	}
	var out [][]int
	cur := make([]int, k)
	var dfs func(depth int)
	dfs = func(depth int) {
		if depth == k {
			cp := make([]int, k)
			copy(cp, cur)
			out = append(out, cp)
			return
		}
		for i := 0; i < n; i++ {
			cur[depth] = i
			dfs(depth + 1)
		}
	}
	dfs(0)
	return out
}

func refV1Run(mode, n, k int) [][]int {
	switch mode {
	case 0:
		return refV1Combinations(n, k)
	case 1:
		return refV1CombinationsWithReplacement(n, k)
	case 2:
		return refV1Permutations(n, k)
	case 3:
		return refV1PermutationsWithReplacement(n, k)
	default:
		return nil
	}
}

func runV1Mode(mode int, list Replacer, k, buf int) chan Replacer {
	switch mode {
	case 0:
		return Combinations(list, k, false, buf)
	case 1:
		return Combinations(list, k, true, buf)
	case 2:
		return Permutations(list, k, false, buf)
	case 3:
		return Permutations(list, k, true, buf)
	default:
		return nil
	}
}

func v1ModeName(mode int) string {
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

func makeIndexReplacer(n int) IntReplacer {
	r := make(IntReplacer, n)
	for i := 0; i < n; i++ {
		r[i] = i
	}
	return r
}

func compareIntSlices(a, b []int) int {
	minLen := len(a)
	if len(b) < minLen {
		minLen = len(b)
	}
	for i := 0; i < minLen; i++ {
		if a[i] < b[i] {
			return -1
		}
		if a[i] > b[i] {
			return 1
		}
	}
	if len(a) < len(b) {
		return -1
	}
	if len(a) > len(b) {
		return 1
	}
	return 0
}

func assertIntMatrixEqual(t *testing.T, got, want [][]int) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("len mismatch: got %d (%v), want %d (%v)", len(got), got, len(want), want)
	}
	for i := 0; i < len(want); i++ {
		if len(got[i]) != len(want[i]) {
			t.Fatalf("element %d len mismatch: got %v, want %v", i, got[i], want[i])
		}
		for j := 0; j < len(want[i]); j++ {
			if got[i][j] != want[i][j] {
				t.Fatalf("element %d mismatch: got %v, want %v", i, got[i], want[i])
			}
		}
	}
}

func assertStrictLexIntMatrix(t *testing.T, seq [][]int) {
	t.Helper()
	for i := 1; i < len(seq); i++ {
		if compareIntSlices(seq[i-1], seq[i]) >= 0 {
			t.Fatalf("not strictly lexicographical at index %d: %v >= %v", i, seq[i-1], seq[i])
		}
	}
}

func intSliceKey(s []int) string {
	return fmt.Sprint(s)
}

func assertUniqueIntMatrix(t *testing.T, seq [][]int) {
	t.Helper()
	seen := make(map[string]struct{}, len(seq))
	for i, elem := range seq {
		key := intSliceKey(elem)
		if _, dup := seen[key]; dup {
			t.Fatalf("duplicate element at index %d: %v", i, elem)
		}
		seen[key] = struct{}{}
	}
}

func assertV1IndexProperties(t *testing.T, mode, n, k int, got [][]int) {
	t.Helper()

	wantCount, ok := cappedV1Count(mode, n, k, v1MaxExhaustiveCount)
	if !ok {
		t.Fatalf("count exceeded limit for mode=%s n=%d k=%d", v1ModeName(mode), n, k)
	}
	if len(got) != wantCount {
		t.Fatalf("%s(n=%d, k=%d): got %d items, want %d", v1ModeName(mode), n, k, len(got), wantCount)
	}

	want := refV1Run(mode, n, k)
	assertIntMatrixEqual(t, got, want)

	for idx, elem := range got {
		if len(elem) != k {
			t.Fatalf("%s(n=%d, k=%d) item %d: len=%d, want %d", v1ModeName(mode), n, k, idx, len(elem), k)
		}
		for _, v := range elem {
			if v < 0 || v >= n {
				t.Fatalf("%s(n=%d, k=%d) item %d: value %d out of [0, %d)", v1ModeName(mode), n, k, idx, v, n)
			}
		}
		switch mode {
		case 0: // Combinations: strictly increasing
			for i := 1; i < len(elem); i++ {
				if elem[i-1] >= elem[i] {
					t.Fatalf("Combinations item %d not strictly increasing: %v", idx, elem)
				}
			}
		case 1: // CombinationsWithReplacement: non-decreasing
			for i := 1; i < len(elem); i++ {
				if elem[i-1] > elem[i] {
					t.Fatalf("CombinationsWithReplacement item %d not non-decreasing: %v", idx, elem)
				}
			}
		case 2: // Permutations: distinct elements
			seen := make(map[int]struct{}, len(elem))
			for _, v := range elem {
				if _, exists := seen[v]; exists {
					t.Fatalf("Permutations item %d contains duplicate %d: %v", idx, v, elem)
				}
				seen[v] = struct{}{}
			}
		}
	}

	switch mode {
	case 0, 1, 3:
		assertStrictLexIntMatrix(t, got)
	case 2:
		assertUniqueIntMatrix(t, got)
	}
}

func TestV1ExhaustiveOracleAndProperties(t *testing.T) {
	for mode := 0; mode < 4; mode++ {
		mode := mode
		t.Run(v1ModeName(mode), func(t *testing.T) {
			for n := 0; n <= 6; n++ {
				items := makeIndexReplacer(n)
				for k := -2; k <= 6; k++ {
					if _, ok := cappedV1Count(mode, n, k, v1MaxExhaustiveCount); !ok {
						continue
					}
					got := collectInts(runV1Mode(mode, items, k, 2))
					assertV1IndexProperties(t, mode, n, k, got)
				}
			}
		})
	}
}

func TestV1AlgebraicRelations(t *testing.T) {
	for n := 0; n <= 5; n++ {
		items := makeIndexReplacer(n)
		for k := 1; k <= 4; k++ {
			if _, ok := cappedV1Count(3, n, k, v1MaxExhaustiveCount); !ok {
				continue
			}

			comb := collectInts(Combinations(items, k, false, 2))
			combRep := collectInts(Combinations(items, k, true, 2))
			perm := collectInts(Permutations(items, k, false, 2))
			permRep := collectInts(Permutations(items, k, true, 2))

			// Inclusion: Comb ⊆ CombRep ⊆ PermRep, and Comb ⊆ Perm ⊆ PermRep.
			combRepSet := make(map[string]struct{}, len(combRep))
			for _, v := range combRep {
				combRepSet[intSliceKey(v)] = struct{}{}
			}
			permRepSet := make(map[string]struct{}, len(permRep))
			for _, v := range permRep {
				permRepSet[intSliceKey(v)] = struct{}{}
			}
			for _, v := range comb {
				if _, ok := combRepSet[intSliceKey(v)]; !ok {
					t.Fatalf("n=%d k=%d: comb element %v missing from combRep", n, k, v)
				}
			}
			for _, v := range combRep {
				if _, ok := permRepSet[intSliceKey(v)]; !ok {
					t.Fatalf("n=%d k=%d: combRep element %v missing from permRep", n, k, v)
				}
			}
			permSet := make(map[string]struct{}, len(perm))
			for _, v := range perm {
				key := intSliceKey(v)
				permSet[key] = struct{}{}
				if _, ok := permRepSet[key]; !ok {
					t.Fatalf("n=%d k=%d: perm element %v missing from permRep", n, k, v)
				}
			}
			for _, v := range comb {
				if _, ok := permSet[intSliceKey(v)]; !ok {
					t.Fatalf("n=%d k=%d: comb element %v missing from perm", n, k, v)
				}
			}

			// Decomposition: expanding Permutations(c, k) for each c in Combinations(n, k) equals Permutations(n, k).
			var expanded [][]int
			for _, c := range comb {
				expanded = append(expanded, collectInts(Permutations(IntReplacer(c), k, false, 2))...)
			}
			assertIntMatrixEqual(t, expanded, perm)

			// Pascal's identity: C(n, k) == [0 + c for C(1..n-1, k-1)] ++ C(1..n-1, k).
			if n >= 1 && k <= n {
				rest := items[1:]
				withHead := collectInts(Combinations(rest, k-1, false, 2))
				withoutHead := collectInts(Combinations(rest, k, false, 2))
				pascal := make([][]int, 0, len(withHead)+len(withoutHead))
				for _, c := range withHead {
					row := make([]int, 1+len(c))
					row[0] = items[0]
					copy(row[1:], c)
					pascal = append(pascal, row)
				}
				pascal = append(pascal, withoutHead...)
				assertIntMatrixEqual(t, comb, pascal)
			}
		}
	}
}

func TestV1BufInvariance(t *testing.T) {
	bufs := []int{-5, -1, 0, 1, 5, 64}
	cases := []struct {
		n int
		k int
	}{
		{0, 0},
		{0, 1},
		{4, -1},
		{4, 0},
		{4, 1},
		{4, 2},
		{4, 3},
		{4, 5},
	}

	for mode := 0; mode < 4; mode++ {
		mode := mode
		t.Run(v1ModeName(mode), func(t *testing.T) {
			for _, tc := range cases {
				items := makeIndexReplacer(tc.n)
				want := collectInts(runV1Mode(mode, items, tc.k, 0))
				for _, buf := range bufs {
					got := collectInts(runV1Mode(mode, items, tc.k, buf))
					assertIntMatrixEqual(t, got, want)
				}
			}
		})
	}
}

func TestV1DuplicateItemsNaturality(t *testing.T) {
	intCases := []struct {
		name  string
		items IntReplacer
	}{
		{name: "mixed_duplicates", items: IntReplacer{10, 10, 20, 10}},
		{name: "all_identical", items: IntReplacer{5, 5, 5}},
	}

	for _, tc := range intCases {
		tc := tc
		t.Run("IntReplacer/"+tc.name, func(t *testing.T) {
			indices := makeIndexReplacer(len(tc.items))
			for mode := 0; mode < 4; mode++ {
				for k := 0; k <= 3; k++ {
					idxOut := collectInts(runV1Mode(mode, indices, k, 2))
					want := make([][]int, len(idxOut))
					for i, row := range idxOut {
						mapped := make([]int, len(row))
						for j, pos := range row {
							mapped[j] = tc.items[pos]
						}
						want[i] = mapped
					}
					got := collectInts(runV1Mode(mode, tc.items, k, 2))
					assertIntMatrixEqual(t, got, want)
				}
			}
		})
	}

	t.Run("StringReplacer/duplicates", func(t *testing.T) {
		items := StringReplacer{"b", "a", "b", "a"}
		indices := makeIndexReplacer(len(items))
		for mode := 0; mode < 4; mode++ {
			for k := 0; k <= 3; k++ {
				idxOut := collectInts(runV1Mode(mode, indices, k, 2))
				want := make([][]string, len(idxOut))
				for i, row := range idxOut {
					mapped := make([]string, len(row))
					for j, pos := range row {
						mapped[j] = items[pos]
					}
					want[i] = mapped
				}
				got := collectStrings(runV1Mode(mode, items, k, 2))
				if !reflect.DeepEqual(got, want) && !(len(got) == 0 && len(want) == 0) {
					t.Fatalf("%s(k=%d): got %v, want %v", v1ModeName(mode), k, got, want)
				}
			}
		}
	})
}
