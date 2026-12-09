package eclipse

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDictionary1(t *testing.T) {
	t.Parallel()

	requireT := require.New(t)

	m := NewMatcher(
		NewDictionaryFilter[int, int](func(o int) []int {
			return []int{o}
		}, ORLabels),
	)

	for i := range 10 {
		m.Add(i)
	}

	itf := Iterator(m.Match(10))
	it := itf(0, 0)
	requireT.Nil(it)

	// ====

	itf = Iterator(m.Match(0))
	it = itf(0, 0)
	requireT.NotNil(it)

	i, ok := it()
	requireT.True(ok)
	requireT.EqualValues(0, i)

	_, ok = it()
	requireT.False(ok)

	// ====

	itf = Iterator(m.Match(1))
	it = itf(0, 0)
	requireT.NotNil(it)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(1, i)

	_, ok = it()
	requireT.False(ok)

	// ====

	itf = Iterator(m.Match(2))
	it = itf(0, 0)
	requireT.NotNil(it)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(2, i)

	_, ok = it()
	requireT.False(ok)

	// ====

	itf = Iterator(m.Match(3))
	it = itf(0, 0)
	requireT.NotNil(it)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(3, i)

	_, ok = it()
	requireT.False(ok)

	// ====

	itf = Iterator(m.Match(4))
	it = itf(0, 0)
	requireT.NotNil(it)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(4, i)

	_, ok = it()
	requireT.False(ok)

	// ====

	itf = Iterator(m.Match(5))
	it = itf(0, 0)
	requireT.NotNil(it)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(5, i)

	_, ok = it()
	requireT.False(ok)

	// ====

	itf = Iterator(m.Match(6))
	it = itf(0, 0)
	requireT.NotNil(it)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(6, i)

	_, ok = it()
	requireT.False(ok)

	// ====

	itf = Iterator(m.Match(7))
	it = itf(0, 0)
	requireT.NotNil(it)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(7, i)

	_, ok = it()
	requireT.False(ok)

	// ====

	itf = Iterator(m.Match(8))
	it = itf(0, 0)
	requireT.NotNil(it)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(8, i)

	_, ok = it()
	requireT.False(ok)

	// ====

	itf = Iterator(m.Match(9))
	it = itf(0, 0)
	requireT.NotNil(it)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(9, i)

	_, ok = it()
	requireT.False(ok)
}

func TestDictionary2(t *testing.T) {
	t.Parallel()

	requireT := require.New(t)

	m := NewMatcher(
		NewDictionaryFilter[int, int](func(o int) []int {
			return []int{
				o,
				o + 1,
			}
		}, ORLabels),
	)

	for i := range 10 {
		m.Add(i)
	}

	itf := Iterator(m.Match(11))
	it := itf(0, 0)
	requireT.Nil(it)

	// ====

	itf = Iterator(m.Match(0))
	it = itf(0, 0)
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

	itf = Iterator(m.Match(1))
	it = itf(0, 0)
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

	_, ok = it()
	requireT.False(ok)

	// ====

	itf = Iterator(m.Match(2))
	it = itf(0, 0)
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

	itf = Iterator(m.Match(3))
	it = itf(0, 0)
	requireT.NotNil(it)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(2, i)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(3, i)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(4, i)

	_, ok = it()
	requireT.False(ok)

	// ====

	itf = Iterator(m.Match(4))
	it = itf(0, 0)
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

	itf = Iterator(m.Match(5))
	it = itf(0, 0)
	requireT.NotNil(it)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(4, i)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(5, i)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(6, i)

	_, ok = it()
	requireT.False(ok)

	// ====

	itf = Iterator(m.Match(6))
	it = itf(0, 0)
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

	itf = Iterator(m.Match(7))
	it = itf(0, 0)
	requireT.NotNil(it)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(6, i)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(7, i)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(8, i)

	_, ok = it()
	requireT.False(ok)

	// ====

	itf = Iterator(m.Match(8))
	it = itf(0, 0)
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

	itf = Iterator(m.Match(9))
	it = itf(0, 0)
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

	itf = Iterator(m.Match(10))
	it = itf(0, 0)
	requireT.NotNil(it)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(9, i)

	_, ok = it()
	requireT.False(ok)
}
