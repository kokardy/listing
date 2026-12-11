package prptest

import (
	"iter"
	"slices"
	"testing"

	"pgregory.net/rapid"
)

type cursorModel struct {
	next      func() ([]int, bool)
	stop      func()
	pos       int
	stopped   bool
	live      [][]int
	snapshots [][]int
	mutated   []bool
}

type iterProtocolMachine struct {
	seq      iter.Seq[[]int]
	expected [][]int
	cursors  []*cursorModel
}

func (m *iterProtocolMachine) cleanup() {
	for _, c := range m.cursors {
		c.stop()
	}
}

func (m *iterProtocolMachine) SpawnPull(t *rapid.T) {
	if len(m.cursors) >= 6 {
		t.Skip("max concurrent cursors reached")
	}
	next, stop := iter.Pull(m.seq)
	m.cursors = append(m.cursors, &cursorModel{
		next: next,
		stop: stop,
	})
}

func (m *iterProtocolMachine) Next(t *rapid.T) {
	if len(m.cursors) == 0 {
		t.Skip("no cursors")
	}
	idx := rapid.IntRange(0, len(m.cursors)-1).Draw(t, "cursorIdx")
	c := m.cursors[idx]

	v, ok := c.next()
	if c.stopped || c.pos >= len(m.expected) {
		if ok || v != nil {
			t.Fatalf("cursor[%d] at pos=%d (stopped=%v, len=%d): next() = (%v, %v), want (nil, false)",
				idx, c.pos, c.stopped, len(m.expected), v, ok)
		}
		return
	}

	if !ok {
		t.Fatalf("cursor[%d] at pos=%d/%d: next() returned ok=false prematurely", idx, c.pos, len(m.expected))
	}
	if v == nil {
		t.Fatalf("cursor[%d] at pos=%d: next() yielded nil slice", idx, c.pos)
	}
	if !slices.Equal(v, m.expected[c.pos]) {
		t.Fatalf("cursor[%d] at pos=%d: got %v, want %v", idx, c.pos, v, m.expected[c.pos])
	}

	c.live = append(c.live, v)
	c.snapshots = append(c.snapshots, slices.Clone(m.expected[c.pos]))
	c.mutated = append(c.mutated, false)
	c.pos++
}

func (m *iterProtocolMachine) Stop(t *rapid.T) {
	if len(m.cursors) == 0 {
		t.Skip("no cursors")
	}
	idx := rapid.IntRange(0, len(m.cursors)-1).Draw(t, "cursorIdx")
	c := m.cursors[idx]
	// Stop must be safe and idempotent even if already stopped.
	c.stop()
	c.stopped = true
}

func (m *iterProtocolMachine) MutateReceived(t *rapid.T) {
	var candidates []int
	for i, c := range m.cursors {
		if len(c.live) > 0 {
			candidates = append(candidates, i)
		}
	}
	if len(candidates) == 0 {
		t.Skip("no received slices to mutate")
	}
	cIdx := rapid.SampledFrom(candidates).Draw(t, "cursorWithLive")
	c := m.cursors[cIdx]
	sIdx := rapid.IntRange(0, len(c.live)-1).Draw(t, "sliceIdx")

	target := c.live[sIdx]
	for i := range target {
		target[i] = -999 - i
	}
	_ = append(target, 77777)
	c.mutated[sIdx] = true
}

func (m *iterProtocolMachine) ForRangeBreak(t *rapid.T) {
	breakAt := rapid.IntRange(0, len(m.expected)+1).Draw(t, "breakAt")
	got := collectYieldPrefixWithContract(t, m.seq, breakAt)
	wantLen := min(breakAt, len(m.expected))
	assertMatrixEqual(t, got, m.expected[:wantLen])
}

func (m *iterProtocolMachine) FullCollect(t *rapid.T) {
	got := slices.Collect(m.seq)
	assertMatrixEqual(t, got, m.expected)
}

func (m *iterProtocolMachine) Check(t *rapid.T) {
	for cIdx, c := range m.cursors {
		if c.pos < 0 || c.pos > len(m.expected) {
			t.Fatalf("cursor[%d] invalid pos %d (expected len=%d)", cIdx, c.pos, len(m.expected))
		}
		for sIdx, live := range c.live {
			if c.mutated[sIdx] {
				continue
			}
			if !slices.Equal(live, c.snapshots[sIdx]) {
				t.Fatalf("cursor[%d] slice[%d] corrupted: got %v, want %v", cIdx, sIdx, live, c.snapshots[sIdx])
			}
		}
	}
}

func TestRapidIteratorProtocolMBT(t *testing.T) {
	t.Parallel()

	rapid.Check(t, func(t *rapid.T) {
		mode := rapid.IntRange(0, 3).Draw(t, "mode")
		items := rapid.SliceOfN(rapid.IntRange(-2, 2), 0, 6).Draw(t, "items")
		k := rapid.IntRange(-1, 5).Draw(t, "k")

		if _, ok := cappedCount(mode, len(items), k, 200); !ok {
			t.Skip("count exceeds MBT limit")
		}

		expected := mapIndices(items, refRun(mode, len(items), k))
		sm := &iterProtocolMachine{
			seq:      runMode(mode, items, k),
			expected: expected,
		}
		defer sm.cleanup()

		t.Repeat(rapid.StateMachineActions(sm))
	})
}

type largeCursor struct {
	next      func() ([]int, bool)
	stop      func()
	pos       int
	stopped   bool
	exhausted bool
}

type largeInterleavedPullMachine struct {
	mode        int
	n           int
	k           int
	seq         iter.Seq[[]int]
	cursors     []*largeCursor
	observed    [][]int
	sawEndCount int
	ended       bool
}

func (m *largeInterleavedPullMachine) cleanup() {
	for _, c := range m.cursors {
		c.stop()
	}
}

func (m *largeInterleavedPullMachine) SpawnPull(t *rapid.T) {
	if len(m.cursors) >= 6 {
		t.Skip("max concurrent cursors reached")
	}
	next, stop := iter.Pull(m.seq)
	m.cursors = append(m.cursors, &largeCursor{
		next: next,
		stop: stop,
	})
}

func (m *largeInterleavedPullMachine) Advance(t *rapid.T) {
	if len(m.cursors) == 0 {
		t.Skip("no cursors")
	}
	idx := rapid.IntRange(0, len(m.cursors)-1).Draw(t, "cursorIdx")
	c := m.cursors[idx]

	steps := rapid.IntRange(1, 3).Draw(t, "steps")
	for range steps {
		v, ok := c.next()
		if c.stopped || c.exhausted {
			if ok || v != nil {
				t.Fatalf("cursor[%d] (stopped=%v, exhausted=%v) returned (%v, %v), want (nil, false)",
					idx, c.stopped, c.exhausted, v, ok)
			}
			continue
		}
		if !ok {
			if v != nil {
				t.Fatalf("cursor[%d] exhausted with non-nil value %v", idx, v)
			}
			c.exhausted = true
			if m.ended && c.pos != m.sawEndCount {
				t.Fatalf("cursor[%d] ended at %d, previously ended at %d", idx, c.pos, m.sawEndCount)
			}
			m.ended = true
			m.sawEndCount = c.pos
			continue
		}
		if v == nil {
			t.Fatalf("cursor[%d] at pos=%d yielded nil slice", idx, c.pos)
		}

		if c.pos < len(m.observed) {
			if !slices.Equal(v, m.observed[c.pos]) {
				t.Fatalf("cursor[%d] at pos=%d diverged: got %v, observed %v", idx, c.pos, v, m.observed[c.pos])
			}
		} else if c.pos == len(m.observed) {
			if m.ended {
				t.Fatalf("cursor[%d] produced pos=%d beyond known end %d", idx, c.pos, m.sawEndCount)
			}
			m.observed = append(m.observed, slices.Clone(v))
		} else {
			t.Fatalf("cursor[%d] jumped ahead to pos=%d (observed=%d)", idx, c.pos, len(m.observed))
		}

		// Mutate caller copy to confirm other cursors stay unaffected.
		for i := range v {
			v[i] = -555
		}
		_ = append(v, 999)

		c.pos++
	}
}

func (m *largeInterleavedPullMachine) Stop(t *rapid.T) {
	if len(m.cursors) == 0 {
		t.Skip("no cursors")
	}
	idx := rapid.IntRange(0, len(m.cursors)-1).Draw(t, "cursorIdx")
	c := m.cursors[idx]
	c.stop()
	c.stopped = true
}

func (m *largeInterleavedPullMachine) Check(t *rapid.T) {
	assertElementConstraints(t, m.mode, m.n, m.k, m.observed)
}

func TestRapidLargeSeqInterleavedPullMBT(t *testing.T) {
	t.Parallel()

	rapid.Check(t, func(t *rapid.T) {
		mode := rapid.IntRange(0, 3).Draw(t, "mode")
		n := rapid.IntRange(15, 50).Draw(t, "n")
		k := rapid.IntRange(5, 20).Draw(t, "k")

		sm := &largeInterleavedPullMachine{
			mode: mode,
			n:    n,
			k:    k,
			seq:  runMode(mode, makeIndices(n), k),
		}
		defer sm.cleanup()

		t.Repeat(rapid.StateMachineActions(sm))
	})
}
