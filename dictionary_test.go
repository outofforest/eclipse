package eclipse

import (
	"slices"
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

func TestDictionaryItems(t *testing.T) {
	// Matched items: 0, 2, 4161, 4163
	f := newDirectFilter[int]([]uint64{
		0b01, 0b0101,
		0b10, 0b1010,
	}).Match(0, IntegrationVariantDirect)

	d := NewDictionaryFilter[[]int, int](func(o []int) []int {
		return o
	}, ANDLabels)

	d.Add([]int{1, 2, 3, 4})   // 0
	d.Add([]int{3, 4, 11, 12}) // 1
	d.Add([]int{1, 2, 5, 6})   // 2
	d.Add([]int{7, 8, 9})      // 3
	for i := 4; i <= 4160; i++ {
		d.Add([]int{10})
	}
	d.Add([]int{3, 4})   // 4161
	d.Add([]int{7, 8})   // 4162
	d.Add([]int{13, 14}) // 4163
	d.Add([]int{11, 12}) // 4164

	items := d.Items(f)
	slices.Sort(items)

	require.Equal(t, []int{1, 2, 3, 4, 5, 6, 13, 14}, items)
}

func TestDictionaryItemsNil(t *testing.T) {
	// Matched items: 0, 2, 4161, 4163
	d := NewDictionaryFilter[[]int, int](func(o []int) []int {
		return o
	}, ANDLabels)

	d.Add([]int{1, 2, 3, 4})   // 0
	d.Add([]int{3, 4, 11, 12}) // 1
	d.Add([]int{1, 2, 5, 6})   // 2
	d.Add([]int{7, 8, 9})      // 3
	for i := 4; i <= 4160; i++ {
		d.Add([]int{10})
	}
	d.Add([]int{3, 4})   // 4161
	d.Add([]int{7, 8})   // 4162
	d.Add([]int{13, 14}) // 4163
	d.Add([]int{11, 12}) // 4164

	items := d.Items(nil)
	slices.Sort(items)

	require.Equal(t, []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14}, items)
}
