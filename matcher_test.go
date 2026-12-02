package eclipse

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFilterMatchIteratorHighDensity(t *testing.T) {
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

	it := m.Match(0)
	for i := range uint64(numOfRecords / 2) {
		ii, ok := it()
		requireT.True(ok)
		requireT.Equal(2*i, ii)
	}
	_, ok := it()
	requireT.False(ok)
}

func TestFilterMatchIteratorLowDensity(t *testing.T) {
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

	it := m.Match(0)
	for i := range uint64(numOfRecords/300 + 1) {
		ii, ok := it()
		requireT.True(ok)
		requireT.Equal(300*i, ii)
	}
	_, ok := it()
	requireT.False(ok)
}
