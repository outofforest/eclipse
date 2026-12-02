package eclipse

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestBucket1(t *testing.T) {
	t.Parallel()

	requireT := require.New(t)

	m := NewMatcher(
		NewBucketFilter[int, int](5, Range[int]{From: 0, To: 10}, func(o int) *Range[int] {
			if o > 10 {
				return nil
			}
			return &Range[int]{From: o, To: o}
		}),
	)

	for i := range 10 {
		m.Add(i)
	}

	it := m.Match(11, 0)
	requireT.Nil(it)

	// ====

	it = m.Match(0, 0)
	requireT.NotNil(it)

	i, ok := it()
	requireT.True(ok)
	requireT.EqualValues(0, i)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(1, i)

	_, ok = it()
	requireT.False(ok)

	// ====

	it = m.Match(1, 0)
	requireT.NotNil(it)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(0, i)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(1, i)

	_, ok = it()
	requireT.False(ok)

	// ====

	it = m.Match(2, 0)
	requireT.NotNil(it)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(2, i)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(3, i)

	_, ok = it()
	requireT.False(ok)

	// ====

	it = m.Match(3, 0)
	requireT.NotNil(it)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(2, i)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(3, i)

	_, ok = it()
	requireT.False(ok)

	// ====

	it = m.Match(4, 0)
	requireT.NotNil(it)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(4, i)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(5, i)

	_, ok = it()
	requireT.False(ok)

	// ====

	it = m.Match(5, 0)
	requireT.NotNil(it)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(4, i)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(5, i)

	_, ok = it()
	requireT.False(ok)

	// ====

	it = m.Match(6, 0)
	requireT.NotNil(it)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(6, i)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(7, i)

	_, ok = it()
	requireT.False(ok)

	// ====

	it = m.Match(7, 0)
	requireT.NotNil(it)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(6, i)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(7, i)

	_, ok = it()
	requireT.False(ok)

	// ====

	it = m.Match(8, 0)
	requireT.NotNil(it)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(8, i)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(9, i)

	_, ok = it()
	requireT.False(ok)

	// ====

	it = m.Match(9, 0)
	requireT.NotNil(it)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(8, i)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(9, i)

	_, ok = it()
	requireT.False(ok)

	// ====

	it = m.Match(10, 0)
	requireT.NotNil(it)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(8, i)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(9, i)

	_, ok = it()
	requireT.False(ok)
}

func TestBucket2(t *testing.T) {
	t.Parallel()

	requireT := require.New(t)

	m := NewMatcher(
		NewBucketFilter[int, int](5, Range[int]{From: 0, To: 10}, func(o int) *Range[int] {
			if o > 10 {
				return nil
			}
			return &Range[int]{From: o, To: o + 1}
		}),
	)

	for i := range 10 {
		m.Add(i)
	}

	it := m.Match(11, 0)
	requireT.Nil(it)

	// ====

	it = m.Match(0, 0)
	requireT.NotNil(it)

	i, ok := it()
	requireT.True(ok)
	requireT.EqualValues(0, i)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(1, i)

	_, ok = it()
	requireT.False(ok)

	// ====

	it = m.Match(1, 0)
	requireT.NotNil(it)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(0, i)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(1, i)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(2, i)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(3, i)

	_, ok = it()
	requireT.False(ok)

	// ====

	it = m.Match(2, 0)
	requireT.NotNil(it)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(1, i)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(2, i)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(3, i)

	_, ok = it()
	requireT.False(ok)

	// ====

	it = m.Match(3, 0)
	requireT.NotNil(it)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(1, i)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(2, i)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(3, i)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(4, i)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(5, i)

	_, ok = it()
	requireT.False(ok)

	// ====

	it = m.Match(4, 0)
	requireT.NotNil(it)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(3, i)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(4, i)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(5, i)

	_, ok = it()
	requireT.False(ok)

	// ====

	it = m.Match(5, 0)
	requireT.NotNil(it)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(3, i)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(4, i)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(5, i)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(6, i)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(7, i)

	_, ok = it()
	requireT.False(ok)

	// ====

	it = m.Match(6, 0)
	requireT.NotNil(it)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(5, i)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(6, i)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(7, i)

	_, ok = it()
	requireT.False(ok)

	// ====

	it = m.Match(7, 0)
	requireT.NotNil(it)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(5, i)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(6, i)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(7, i)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(8, i)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(9, i)

	_, ok = it()
	requireT.False(ok)

	// ====

	it = m.Match(8, 0)
	requireT.NotNil(it)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(7, i)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(8, i)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(9, i)

	_, ok = it()
	requireT.False(ok)

	// ====

	it = m.Match(9, 0)
	requireT.NotNil(it)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(7, i)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(8, i)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(9, i)

	_, ok = it()
	requireT.False(ok)

	// ====

	it = m.Match(10, 0)
	requireT.NotNil(it)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(7, i)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(8, i)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(9, i)

	_, ok = it()
	requireT.False(ok)
}
