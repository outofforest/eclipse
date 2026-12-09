package eclipse

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestBucketPoints(t *testing.T) {
	t.Parallel()

	requireT := require.New(t)

	m := NewMatcher(
		NewBucketFilter[int, int](2, func(o int) *Range[int] {
			if o > 11 {
				return nil
			}
			return new(Point[int](o))
		}),
	)

	for i := range 10 {
		m.Add(i)
	}

	itf := Iterator(m.Match(12))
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

	_, ok = it()
	requireT.False(ok)

	// ====

	itf = Iterator(m.Match(2))
	it = itf(0, 0)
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

	itf = Iterator(m.Match(3))
	it = itf(0, 0)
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

	itf = Iterator(m.Match(4))
	it = itf(0, 0)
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

	itf = Iterator(m.Match(5))
	it = itf(0, 0)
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

	itf = Iterator(m.Match(6))
	it = itf(0, 0)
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

	itf = Iterator(m.Match(7))
	it = itf(0, 0)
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

	itf = Iterator(m.Match(8))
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

	_, ok = it()
	requireT.False(ok)
}

func TestBucketRanges(t *testing.T) {
	t.Parallel()

	requireT := require.New(t)

	m := NewMatcher(
		NewBucketFilter[int, int](2, func(o int) *Range[int] {
			if o > 10 {
				return nil
			}
			return new(FromTo[int](o, o+1))
		}),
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

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(3, i)

	_, ok = it()
	requireT.False(ok)

	// ====

	itf = Iterator(m.Match(2))
	it = itf(0, 0)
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

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(5, i)

	_, ok = it()
	requireT.False(ok)

	// ====

	itf = Iterator(m.Match(4))
	it = itf(0, 0)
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

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(7, i)

	_, ok = it()
	requireT.False(ok)

	// ====

	itf = Iterator(m.Match(6))
	it = itf(0, 0)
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

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(9, i)

	_, ok = it()
	requireT.False(ok)

	// ====

	itf = Iterator(m.Match(8))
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

	_, ok = it()
	requireT.False(ok)
}

func TestBucketHoles(t *testing.T) {
	t.Parallel()

	requireT := require.New(t)

	m := NewMatcher(
		NewBucketFilter[Range[int], int](2, func(o Range[int]) *Range[int] {
			return &o
		}),
	)

	m.Add(Point[int](2))
	m.Add(Point[int](4))
	m.Add(Point[int](8))
	m.Add(Point[int](10))

	// =======

	itf := Iterator(m.Match(Point[int](0)))
	it := itf(0, 0)
	requireT.NotNil(it)

	_, ok := it()
	requireT.False(ok)

	// =======

	itf = Iterator(m.Match(Point[int](1)))
	it = itf(0, 0)
	requireT.NotNil(it)

	_, ok = it()
	requireT.False(ok)

	// =========

	itf = Iterator(m.Match(Point[int](2)))
	it = itf(0, 0)
	requireT.NotNil(it)

	i, ok := it()
	requireT.True(ok)
	requireT.EqualValues(0, i)

	_, ok = it()
	requireT.False(ok)

	// =========

	itf = Iterator(m.Match(Point[int](3)))
	it = itf(0, 0)
	requireT.NotNil(it)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(0, i)

	_, ok = it()
	requireT.False(ok)

	// =========

	itf = Iterator(m.Match(Point[int](4)))
	it = itf(0, 0)
	requireT.NotNil(it)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(1, i)

	_, ok = it()
	requireT.False(ok)

	// =========

	itf = Iterator(m.Match(Point[int](5)))
	it = itf(0, 0)
	requireT.NotNil(it)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(1, i)

	_, ok = it()
	requireT.False(ok)

	// =========

	itf = Iterator(m.Match(Point[int](6)))
	it = itf(0, 0)
	requireT.NotNil(it)

	_, ok = it()
	requireT.False(ok)

	// =========

	itf = Iterator(m.Match(Point[int](7)))
	it = itf(0, 0)
	requireT.NotNil(it)

	_, ok = it()
	requireT.False(ok)

	// =========

	itf = Iterator(m.Match(Point[int](8)))
	it = itf(0, 0)
	requireT.NotNil(it)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(2, i)

	_, ok = it()
	requireT.False(ok)

	// =========

	itf = Iterator(m.Match(Point[int](9)))
	it = itf(0, 0)
	requireT.NotNil(it)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(2, i)

	_, ok = it()
	requireT.False(ok)
}

func TestBucketBiggerRanges(t *testing.T) {
	t.Parallel()

	requireT := require.New(t)

	m := NewMatcher(
		NewBucketFilter[Range[int], int](3, func(o Range[int]) *Range[int] {
			return &o
		}),
	)

	// range 1
	m.Add(Point[int](3))
	// range 2
	m.Add(Point[int](6))
	m.Add(Point[int](7))
	// range 4
	m.Add(Point[int](12))
	m.Add(Point[int](14))

	// =======

	itf := Iterator(m.Match(FromTo[int](1, 2)))
	it := itf(0, 0)
	requireT.NotNil(it)

	_, ok := it()
	requireT.False(ok)

	itf = Iterator(m.Match(FromTo[int](15, 16)))
	it = itf(0, 0)
	requireT.NotNil(it)

	_, ok = it()
	requireT.False(ok)

	// =========

	itf = Iterator(m.Match(FromTo[int](2, 3)))
	it = itf(0, 0)
	requireT.NotNil(it)

	i, ok := it()
	requireT.True(ok)
	requireT.EqualValues(0, i)

	_, ok = it()
	requireT.False(ok)

	// =========

	itf = Iterator(m.Match(FromTo[int](2, 5)))
	it = itf(0, 0)
	requireT.NotNil(it)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(0, i)

	_, ok = it()
	requireT.False(ok)

	// =========

	itf = Iterator(m.Match(FromTo[int](2, 6)))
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

	// =========

	itf = Iterator(m.Match(FromTo[int](9, 12)))
	it = itf(0, 0)
	requireT.NotNil(it)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(3, i)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(4, i)

	_, ok = it()
	requireT.False(ok)

	// =========

	itf = Iterator(m.Match(FromTo[int](6, 14)))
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

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(4, i)

	_, ok = it()
	requireT.False(ok)

	// =========

	itf = Iterator(m.Match(FromTo[int](5, 14)))
	it = itf(0, 0)
	requireT.Nil(it)

	// =========

	itf = Iterator(m.Match(FromTo[int](9, 15)))
	it = itf(0, 0)
	requireT.NotNil(it)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(3, i)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(4, i)

	_, ok = it()
	requireT.False(ok)
}

func TestBucketOutOfOrder(t *testing.T) {
	t.Parallel()

	requireT := require.New(t)

	m := NewMatcher(
		NewBucketFilter[Range[int], int](3, func(o Range[int]) *Range[int] {
			return &o
		}),
	)

	m.Add(Point[int](12))
	m.Add(Point[int](3))
	m.Add(Point[int](15))
	m.Add(Point[int](6))
	m.Add(Point[int](7))
	m.Add(Point[int](14))

	// =======

	itf := Iterator(m.Match(FromTo[int](1, 2)))
	it := itf(0, 0)
	requireT.NotNil(it)

	_, ok := it()
	requireT.False(ok)

	itf = Iterator(m.Match(FromTo[int](9, 11)))
	it = itf(0, 0)
	requireT.NotNil(it)

	_, ok = it()
	requireT.False(ok)

	itf = Iterator(m.Match(FromTo[int](18, 19)))
	it = itf(0, 0)
	requireT.NotNil(it)

	_, ok = it()
	requireT.False(ok)

	// =========

	itf = Iterator(m.Match(FromTo[int](2, 3)))
	it = itf(0, 0)
	requireT.NotNil(it)

	i, ok := it()
	requireT.True(ok)
	requireT.EqualValues(1, i)

	_, ok = it()
	requireT.False(ok)

	// =========

	itf = Iterator(m.Match(FromTo[int](2, 5)))
	it = itf(0, 0)
	requireT.NotNil(it)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(1, i)

	_, ok = it()
	requireT.False(ok)

	// =========

	itf = Iterator(m.Match(FromTo[int](2, 6)))
	it = itf(0, 0)
	requireT.NotNil(it)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(1, i)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(3, i)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(4, i)

	_, ok = it()
	requireT.False(ok)

	// =========

	itf = Iterator(m.Match(FromTo[int](9, 12)))
	it = itf(0, 0)
	requireT.NotNil(it)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(0, i)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(5, i)

	_, ok = it()
	requireT.False(ok)

	// =========

	itf = Iterator(m.Match(FromTo[int](6, 14)))
	it = itf(0, 0)
	requireT.NotNil(it)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(0, i)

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

	// =========

	itf = Iterator(m.Match(FromTo[int](5, 14)))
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
	requireT.EqualValues(3, i)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(4, i)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(5, i)

	_, ok = it()
	requireT.False(ok)

	// =========

	itf = Iterator(m.Match(FromTo[int](9, 15)))
	it = itf(0, 0)
	requireT.NotNil(it)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(0, i)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(2, i)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(5, i)

	_, ok = it()
	requireT.False(ok)

	// =========

	itf = Iterator(m.Match(FromTo[int](15, 16)))
	it = itf(0, 0)
	requireT.NotNil(it)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(2, i)

	_, ok = it()
	requireT.False(ok)
}

func TestBucketLowBound(t *testing.T) {
	t.Parallel()

	requireT := require.New(t)

	m := NewMatcher(
		NewBucketFilter[Range[int], int](3, func(o Range[int]) *Range[int] {
			return &o
		}),
	)

	m.Add(Point[int](14))
	m.Add(Point[int](3))
	m.Add(Point[int](15))
	m.Add(Point[int](7))
	m.Add(Point[int](12))
	m.Add(Point[int](6))

	// =========

	itf := Iterator(m.Match(FromTo[int](3, 15)))
	it := itf(0, 0)
	requireT.Nil(it)

	// =========

	itf = Iterator(m.Match(FromTo[int](6, 15)))
	it = itf(0, 0)
	requireT.NotNil(it)

	i, ok := it()
	requireT.True(ok)
	requireT.EqualValues(0, i)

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

	// =========

	itf = Iterator(m.Match(FromTo[int](7, 15)))
	it = itf(0, 0)
	requireT.NotNil(it)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(0, i)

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

	// =========

	itf = Iterator(m.Match(FromTo[int](12, 15)))
	it = itf(0, 0)
	requireT.NotNil(it)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(0, i)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(2, i)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(4, i)

	_, ok = it()
	requireT.False(ok)

	// =========

	itf = Iterator(m.Match(FromTo[int](14, 15)))
	it = itf(0, 0)
	requireT.NotNil(it)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(0, i)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(2, i)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(4, i)

	_, ok = it()
	requireT.False(ok)

	// =========

	itf = Iterator(m.Match(FromTo[int](15, 15)))
	it = itf(0, 0)
	requireT.NotNil(it)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(2, i)

	_, ok = it()
	requireT.False(ok)
}

func TestBucketHighBound(t *testing.T) {
	t.Parallel()

	requireT := require.New(t)

	m := NewMatcher(
		NewBucketFilter[Range[int], int](3, func(o Range[int]) *Range[int] {
			return &o
		}),
	)

	m.Add(Point[int](14))
	m.Add(Point[int](3))
	m.Add(Point[int](15))
	m.Add(Point[int](7))
	m.Add(Point[int](12))
	m.Add(Point[int](6))

	// =========

	itf := Iterator(m.Match(FromTo[int](3, 15)))
	it := itf(0, 0)
	requireT.Nil(it)

	// =========

	itf = Iterator(m.Match(FromTo[int](3, 14)))
	it = itf(0, 0)
	requireT.NotNil(it)

	i, ok := it()
	requireT.True(ok)
	requireT.EqualValues(0, i)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(1, i)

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

	// =========

	itf = Iterator(m.Match(FromTo[int](3, 12)))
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
	requireT.EqualValues(3, i)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(4, i)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(5, i)

	_, ok = it()
	requireT.False(ok)

	// =========

	itf = Iterator(m.Match(FromTo[int](3, 7)))
	it = itf(0, 0)
	requireT.NotNil(it)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(1, i)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(3, i)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(5, i)

	_, ok = it()
	requireT.False(ok)

	// =========

	itf = Iterator(m.Match(FromTo[int](3, 6)))
	it = itf(0, 0)
	requireT.NotNil(it)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(1, i)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(3, i)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(5, i)

	_, ok = it()
	requireT.False(ok)

	// =========

	itf = Iterator(m.Match(FromTo[int](3, 3)))
	it = itf(0, 0)
	requireT.NotNil(it)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(1, i)

	_, ok = it()
	requireT.False(ok)
}
