package prptest

import (
	"cmp"
	"fmt"
	"iter"
	"reflect"
	"slices"
	"testing"

	"github.com/kokardy/listing/v2"
	"pgregory.net/rapid"
)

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

func cappedCount(mode, n, k, limit int) (int, bool) {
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

func refRun(mode, n, k int) [][]int {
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

func runMode[S ~[]E, E any](mode int, items S, k int) iter.Seq[S] {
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

func modeName(mode int) string {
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

func mapIndices[S ~[]E, E any](items S, idxRows [][]int) []S {
	out := make([]S, len(idxRows))
	for i, row := range idxRows {
		mapped := make(S, len(row))
		for j, pos := range row {
			mapped[j] = items[pos]
		}
		out[i] = mapped
	}
	return out
}

func assertMatrixEqual[S ~[]E, E comparable](t rapid.TB, got, want []S) {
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

func assertStrictLexOrder[S ~[]E, E cmp.Ordered](t rapid.TB, seq []S) {
	t.Helper()
	for i := 1; i < len(seq); i++ {
		if slices.Compare(seq[i-1], seq[i]) >= 0 {
			t.Fatalf("not strictly lexicographical at index %d: %v >= %v", i, seq[i-1], seq[i])
		}
	}
}

func assertElementConstraints(t rapid.TB, mode, n, k int, seq [][]int) {
	t.Helper()
	for idx, elem := range seq {
		if elem == nil {
			t.Fatalf("%s(n=%d, k=%d) item %d is nil", modeName(mode), n, k, idx)
		}
		if len(elem) != k {
			t.Fatalf("%s(n=%d, k=%d) item %d len=%d, want %d", modeName(mode), n, k, idx, len(elem), k)
		}
		for _, v := range elem {
			if v < 0 || v >= n {
				t.Fatalf("%s(n=%d, k=%d) item %d value %d out of [0, %d)", modeName(mode), n, k, idx, v, n)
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
	assertStrictLexOrder(t, seq)
}

func collectYieldPrefixWithContract[S ~[]E, E any](t rapid.TB, seq iter.Seq[S], breakAt int) []S {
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

func TestRapidOracleAndProperties(t *testing.T) {
	t.Parallel()

	rapid.Check(t, func(t *rapid.T) {
		mode := rapid.IntRange(0, 3).Draw(t, "mode")
		n := rapid.IntRange(0, 8).Draw(t, "n")
		k := rapid.IntRange(-3, 9).Draw(t, "k")

		items := makeIndices(n)
		seq := runMode(mode, items, k)

		const maxExhaustive = 3000
		wantCount, smallEnough := cappedCount(mode, n, k, maxExhaustive)
		if !smallEnough {
			limit := rapid.IntRange(1, 50).Draw(t, "limit")
			prefix := collectYieldPrefixWithContract(t, seq, limit)
			if len(prefix) != limit {
				t.Fatalf("%s(n=%d, k=%d): prefix len = %d, want %d", modeName(mode), n, k, len(prefix), limit)
			}
			assertElementConstraints(t, mode, n, k, prefix)
			return
		}

		got := slices.Collect(seq)
		if len(got) != wantCount {
			t.Fatalf("%s(n=%d, k=%d): len = %d, want %d", modeName(mode), n, k, len(got), wantCount)
		}
		want := refRun(mode, n, k)
		assertMatrixEqual(t, got, want)
		assertElementConstraints(t, mode, n, k, got)
	})
}

func TestRapidDuplicateItemsNaturality(t *testing.T) {
	t.Parallel()

	type customItem struct {
		ID   int
		Tag  string
		Flag bool
	}
	type customSlice []customItem

	const maxItemsLimit = 2000

	t.Run("int_slice", func(t *testing.T) {
		t.Parallel()
		rapid.Check(t, func(t *rapid.T) {
			mode := rapid.IntRange(0, 3).Draw(t, "mode")
			items := rapid.SliceOfN(rapid.IntRange(-2, 2), 0, 7).Draw(t, "items")
			k := rapid.IntRange(-2, 6).Draw(t, "k")
			if _, ok := cappedCount(mode, len(items), k, maxItemsLimit); !ok {
				t.Skip("count exceeds limit")
			}
			idxRows := slices.Collect(runMode(mode, makeIndices(len(items)), k))
			want := mapIndices(items, idxRows)
			got := slices.Collect(runMode(mode, items, k))
			assertMatrixEqual(t, got, want)
		})
	})

	t.Run("string_slice", func(t *testing.T) {
		t.Parallel()
		strGen := rapid.SampledFrom([]string{"a", "b", "c", ""})
		rapid.Check(t, func(t *rapid.T) {
			mode := rapid.IntRange(0, 3).Draw(t, "mode")
			items := rapid.SliceOfN(strGen, 0, 7).Draw(t, "items")
			k := rapid.IntRange(-2, 6).Draw(t, "k")
			if _, ok := cappedCount(mode, len(items), k, maxItemsLimit); !ok {
				t.Skip("count exceeds limit")
			}
			idxRows := slices.Collect(runMode(mode, makeIndices(len(items)), k))
			want := mapIndices(items, idxRows)
			got := slices.Collect(runMode(mode, items, k))
			assertMatrixEqual(t, got, want)
		})
	})

	t.Run("named_struct_slice", func(t *testing.T) {
		t.Parallel()
		elemGen := rapid.Custom(func(t *rapid.T) customItem {
			return customItem{
				ID:   rapid.IntRange(0, 2).Draw(t, "id"),
				Tag:  rapid.SampledFrom([]string{"x", "y"}).Draw(t, "tag"),
				Flag: rapid.Bool().Draw(t, "flag"),
			}
		})
		wantType := reflect.TypeOf(customSlice(nil))
		rapid.Check(t, func(t *rapid.T) {
			mode := rapid.IntRange(0, 3).Draw(t, "mode")
			raw := rapid.SliceOfN(elemGen, 0, 6).Draw(t, "items")
			items := customSlice(raw)
			k := rapid.IntRange(-2, 5).Draw(t, "k")
			if _, ok := cappedCount(mode, len(items), k, maxItemsLimit); !ok {
				t.Skip("count exceeds limit")
			}
			idxRows := slices.Collect(runMode(mode, makeIndices(len(items)), k))
			want := mapIndices(items, idxRows)
			got := slices.Collect(runMode(mode, items, k))
			assertMatrixEqual(t, got, want)
			for i, elem := range got {
				if elem == nil {
					t.Fatalf("item %d is nil", i)
				}
				if reflect.TypeOf(elem) != wantType {
					t.Fatalf("item %d type = %v, want %v", i, reflect.TypeOf(elem), wantType)
				}
			}
		})
	})
}

func TestRapidAlgebraicRelations(t *testing.T) {
	t.Parallel()

	rapid.Check(t, func(t *rapid.T) {
		n := rapid.IntRange(0, 6).Draw(t, "n")
		k := rapid.IntRange(0, 5).Draw(t, "k")

		const maxLimit = 2000
		for mode := range 4 {
			if _, ok := cappedCount(mode, n, k, maxLimit); !ok {
				t.Skip("count exceeds algebraic test limit")
			}
		}

		items := makeIndices(n)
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
		// and sorting equals Permutations(items, k).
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

		// Complement bijection for Combinations: { items \ c | c in C(items, k) } == C(items, n-k).
		if k <= n {
			complements := make([][]int, 0, len(comb))
			for _, c := range comb {
				inC := make([]bool, n)
				for _, idx := range c {
					inC[idx] = true
				}
				comp := make([]int, 0, n-k)
				for i := range n {
					if !inC[i] {
						comp = append(comp, i)
					}
				}
				complements = append(complements, comp)
			}
			slices.SortFunc(complements, slices.Compare)
			wantComp := slices.Collect(listing.Combinations(items, n-k))
			assertMatrixEqual(t, complements, wantComp)
		}

		// Permutation prefix relation: every (k-1)-prefix of P(n, k) is in P(n, k-1).
		if k >= 1 && k <= n {
			prevPerms := slices.Collect(listing.Permutations(items, k-1))
			prevSet := make(map[string]struct{}, len(prevPerms))
			for _, p := range prevPerms {
				prevSet[fmt.Sprint(p)] = struct{}{}
			}
			for _, p := range perm {
				if _, ok := prevSet[fmt.Sprint(p[:k-1])]; !ok {
					t.Fatalf("n=%d k=%d: prefix %v of %v not in P(n, k-1)", n, k, p[:k-1], p)
				}
			}
		}
	})
}

func TestRapidLargeInputPrefixAndEarlyBreak(t *testing.T) {
	t.Parallel()

	rapid.Check(t, func(t *rapid.T) {
		mode := rapid.IntRange(0, 3).Draw(t, "mode")
		n := rapid.IntRange(15, 80).Draw(t, "n")
		k := rapid.IntRange(5, 30).Draw(t, "k")
		limit := rapid.IntRange(1, 60).Draw(t, "limit")

		if mode == 0 || mode == 2 {
			// Ensure k <= n for non-replacement modes so prefix has items.
			if k > n {
				k = n
			}
		}

		items := makeIndices(n)
		seq := runMode(mode, items, k)

		wantLen := limit
		if exact, ok := cappedCount(mode, n, k, limit); ok {
			wantLen = exact
		}

		yieldPrefix := collectYieldPrefixWithContract(t, seq, limit)
		if len(yieldPrefix) != wantLen {
			t.Fatalf("%s(n=%d, k=%d): yield prefix len = %d, want %d", modeName(mode), n, k, len(yieldPrefix), wantLen)
		}
		assertElementConstraints(t, mode, n, k, yieldPrefix)

		// Compare with iter.Pull and verify slice mutation isolation across pulls.
		next, stop := iter.Pull(seq)
		defer stop()
		pullPrefix := make([][]int, 0, wantLen)
		for range limit {
			v, ok := next()
			if !ok {
				break
			}
			if v == nil {
				t.Fatal("Pull yielded nil slice")
			}
			pullPrefix = append(pullPrefix, slices.Clone(v))
			for i := range v {
				v[i] = -777
			}
			_ = append(v, 888)
		}
		stop()
		if v, ok := next(); ok {
			t.Fatalf("stopped Pull yielded (%v, true), want ok=false", v)
		}
		assertMatrixEqual(t, pullPrefix, yieldPrefix)
	})
}

func TestRapidYieldedSliceMutationIsolation(t *testing.T) {
	t.Parallel()

	rapid.Check(t, func(t *rapid.T) {
		mode := rapid.IntRange(0, 3).Draw(t, "mode")
		items := rapid.SliceOfN(rapid.IntRange(-10, 10), 0, 6).Draw(t, "items")
		k := rapid.IntRange(-1, 5).Draw(t, "k")
		if _, ok := cappedCount(mode, len(items), k, 500); !ok {
			t.Skip("count exceeds limit")
		}

		seq := runMode(mode, items, k)
		baseline := slices.Collect(seq)

		var live [][]int
		var snapshots [][]int
		for elem := range seq {
			snapshots = append(snapshots, slices.Clone(elem))
			live = append(live, elem)

			// Mutate yielded slice in-place conditionally or unconditionally.
			if rapid.Bool().Draw(t, "mutateNow") {
				for i := range elem {
					elem[i] = rapid.IntRange(-999, -100).Draw(t, "poison")
				}
				_ = append(elem, 12345)
				// Mark snapshot as mutated by skipping check for this index via nil sentinel.
				snapshots[len(snapshots)-1] = nil
			}
		}

		if len(live) != len(baseline) {
			t.Fatalf("len mismatch after mutation pass: got %d, want %d", len(live), len(baseline))
		}
		for i := range live {
			if snapshots[i] != nil && !slices.Equal(live[i], baseline[i]) {
				t.Fatalf("unmutated slice %d corrupted: got %v, want %v", i, live[i], baseline[i])
			}
		}

		// Subsequent full iteration must match baseline untouched.
		assertMatrixEqual(t, slices.Collect(seq), baseline)
	})
}
