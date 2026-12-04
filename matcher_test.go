package eclipse

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMatcherIteratorHighDensity(t *testing.T) {
	t.Parallel()

	requireT := require.New(t)

	m := NewMatcher(
		NewBoolFilter[int](func(v int) bool {
			return v%2 == 0
		}),
	)

	for i := range numOfRecords {
		m.Add(i)
	}

	itf := m.Match(0)

	for range 2 {
		it := itf(0)
		for i := range uint64(numOfRecords / 2) {
			ii, ok := it()
			requireT.True(ok)
			requireT.Equal(2*i, ii)
		}
		_, ok := it()
		requireT.False(ok)
	}
}

func TestMatcherIteratorLowDensity(t *testing.T) {
	t.Parallel()

	requireT := require.New(t)

	m := NewMatcher(
		NewBoolFilter[int](func(v int) bool {
			return v%300 == 0
		}),
	)

	for i := range numOfRecords {
		m.Add(i)
	}

	itf := m.Match(0)

	for range 2 {
		it := itf(0)
		for i := range uint64(numOfRecords/300 + 1) {
			ii, ok := it()
			requireT.True(ok)
			requireT.Equal(300*i, ii)
		}
		_, ok := it()
		requireT.False(ok)
	}
}

func TestMatcherIteratorForward1(t *testing.T) {
	t.Parallel()

	requireT := require.New(t)

	m := NewMatcher(
		NewBoolFilter[int](func(v int) bool {
			return v%2 == 0
		}),
	)

	for i := range numOfRecords {
		m.Add(i)
	}

	itf := m.Match(0)

	for range 2 {
		it := itf(1)
		for i := range uint64(numOfRecords/2 - 1) {
			ii, ok := it()
			requireT.True(ok)
			requireT.Equal(2*(i+1), ii)
		}
		_, ok := it()
		requireT.False(ok)
	}
}

func TestMatcherIteratorForward2(t *testing.T) {
	t.Parallel()

	requireT := require.New(t)

	m := NewMatcher(
		NewBoolFilter[int](func(v int) bool {
			return v%2 == 0
		}),
	)

	for i := range numOfRecords {
		m.Add(i)
	}

	itf := m.Match(0)

	for range 2 {
		it := itf(2)
		for i := range uint64(numOfRecords/2 - 1) {
			ii, ok := it()
			requireT.True(ok)
			requireT.Equal(2*i+2, ii)
		}
		_, ok := it()
		requireT.False(ok)
	}
}

func TestMatcherIteratorForward4096(t *testing.T) {
	t.Parallel()

	requireT := require.New(t)

	m := NewMatcher(
		NewBoolFilter[int](func(v int) bool {
			return v%2 == 0
		}),
	)

	for i := range numOfRecords {
		m.Add(i)
	}

	itf := m.Match(0)

	for range 2 {
		it := itf(4096)
		for i := range uint64((numOfRecords - 4096) / 2) {
			ii, ok := it()
			requireT.True(ok)
			requireT.Equal(2*i+4096, ii)
		}
		_, ok := it()
		requireT.False(ok)
	}
}

func TestMatcherIteratorForward4160(t *testing.T) {
	t.Parallel()

	requireT := require.New(t)

	m := NewMatcher(
		NewBoolFilter[int](func(v int) bool {
			return v%2 == 0
		}),
	)

	for i := range numOfRecords {
		m.Add(i)
	}

	itf := m.Match(0)

	for range 2 {
		it := itf(4160)
		for i := range uint64((numOfRecords - 4160) / 2) {
			ii, ok := it()
			requireT.True(ok)
			requireT.Equal(2*i+4160, ii)
		}
		_, ok := it()
		requireT.False(ok)
	}
}

func TestMatcherIteratorForward4161(t *testing.T) {
	t.Parallel()

	requireT := require.New(t)

	m := NewMatcher(
		NewBoolFilter[int](func(v int) bool {
			return v%2 == 0
		}),
	)

	for i := range numOfRecords {
		m.Add(i)
	}

	itf := m.Match(0)

	for range 2 {
		it := itf(4161)
		for i := range uint64((numOfRecords - 4161) / 2) {
			ii, ok := it()
			requireT.True(ok)
			requireT.Equal(2*i+4162, ii)
		}
		_, ok := it()
		requireT.False(ok)
	}
}
