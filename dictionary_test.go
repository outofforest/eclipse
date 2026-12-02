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
		}, OR),
	)

	for i := range 10 {
		m.Add(i)
	}

	it := m.Match(10, 0)
	requireT.Nil(it)

	// ====

	it = m.Match(0, 0)
	requireT.NotNil(it)

	i, ok := it()
	requireT.True(ok)
	requireT.EqualValues(0, i)

	_, ok = it()
	requireT.False(ok)

	// ====

	it = m.Match(1, 0)
	requireT.NotNil(it)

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

	_, ok = it()
	requireT.False(ok)

	// ====

	it = m.Match(3, 0)
	requireT.NotNil(it)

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

	_, ok = it()
	requireT.False(ok)

	// ====

	it = m.Match(5, 0)
	requireT.NotNil(it)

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

	_, ok = it()
	requireT.False(ok)

	// ====

	it = m.Match(7, 0)
	requireT.NotNil(it)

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

	_, ok = it()
	requireT.False(ok)

	// ====

	it = m.Match(9, 0)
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
		}, OR),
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
	requireT.EqualValues(9, i)

	_, ok = it()
	requireT.False(ok)
}
