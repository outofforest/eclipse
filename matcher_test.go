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

	itf := Iterator(m.Match(0))

	for range 2 {
		it := itf(0, 0)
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

	itf := Iterator(m.Match(0))

	for range 2 {
		it := itf(0, 0)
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

	itf := Iterator(m.Match(0))

	for range 2 {
		it := itf(0, 1)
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

	itf := Iterator(m.Match(0))

	for range 2 {
		it := itf(0, 2)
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

	itf := Iterator(m.Match(0))

	for range 2 {
		it := itf(0, 4096)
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

	itf := Iterator(m.Match(0))

	for range 2 {
		it := itf(0, 4160)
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

	itf := Iterator(m.Match(0))

	for range 2 {
		it := itf(0, 4161)
		for i := range uint64((numOfRecords - 4161) / 2) {
			ii, ok := it()
			requireT.True(ok)
			requireT.Equal(2*i+4162, ii)
		}
		_, ok := it()
		requireT.False(ok)
	}
}

func TestMatcherIteratorShift(t *testing.T) {
	t.Parallel()

	requireT := require.New(t)

	m := NewMatcher(
		NewBoolFilter[int](func(v int) bool {
			return v%3 == 0
		}),
	)

	for i := range 6 {
		m.Add(i)
	}

	itf := Iterator(m.Match(0))

	it := itf(0, 0)
	i, ok := it()
	requireT.True(ok)
	requireT.EqualValues(0, i)
	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(3, i)
	_, ok = it()
	requireT.False(ok)

	it = itf(1, 0)
	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(2, i)
	_, ok = it()
	requireT.False(ok)

	it = itf(2, 0)
	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(1, i)
	_, ok = it()
	requireT.False(ok)

	it = itf(3, 0)
	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(0, i)
	_, ok = it()
	requireT.False(ok)

	it = itf(4, 0)
	_, ok = it()
	requireT.False(ok)

	it = itf(0, 1)
	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(3, i)
	_, ok = it()
	requireT.False(ok)

	it = itf(1, 1)
	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(2, i)
	_, ok = it()
	requireT.False(ok)

	it = itf(2, 1)
	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(1, i)
	_, ok = it()
	requireT.False(ok)

	it = itf(3, 1)
	_, ok = it()
	requireT.False(ok)
}

func TestORDirect(t *testing.T) {
	t.Parallel()

	requireT := require.New(t)

	l1 := []uint64{0b11, 0b0001, 0b0010, 0b1, 0b0100}
	l2 := []uint64{0b11, 0b0010, 0b0100, 0b1, 0b1000, 0b1, 0b0010}
	l3 := []uint64{0b11, 0b0100, 0b1000, 0b1, 0b0001}

	or := OR[int](
		newDirectFilter[int](l1),
		newDirectFilter[int](l2),
		newDirectFilter[int](l3),
	).Match(0, IntegrationVariantDirect)(0)

	result := newResult()
	requireT.True(or(&result))
	requireT.Equal(
		Chunk{
			0b0111, 0b1110, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0,
			0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0,
			0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0,
			0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0,
		},
		result,
	)

	result = newResult()
	requireT.True(or(&result))
	requireT.Equal(
		Chunk{
			0b1101, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0,
			0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0,
			0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0,
			0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0,
		},
		result,
	)

	result = newResult()
	requireT.True(or(&result))
	requireT.Equal(
		Chunk{
			0b0010, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0,
			0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0,
			0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0,
			0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0,
		},
		result,
	)

	result = newResult()
	requireT.False(or(&result))
	requireT.Zero(result)
}

func TestOROr(t *testing.T) {
	t.Parallel()

	requireT := require.New(t)

	l1 := []uint64{0b11, 0b000100000000, 0b001000000000, 0b1, 0b010000000000}
	l2 := []uint64{0b11, 0b001000000000, 0b010000000000, 0b1, 0b100000000000, 0b1, 0b001000000000}
	l3 := []uint64{0b11, 0b010000000000, 0b100000000000, 0b1, 0b000100000000}

	or := OR[int](
		newDirectFilter[int](l1),
		newDirectFilter[int](l2),
		newDirectFilter[int](l3),
	).Match(0, IntegrationVariantOR)(0)

	result := newResult()
	requireT.True(or(&result))
	requireT.Equal(
		Chunk{
			0b011111111111, 0b111011111111, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff,
			0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff,
			0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff,
			0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff,
		},
		result,
	)

	result = newResult()
	requireT.True(or(&result))
	requireT.Equal(
		Chunk{
			0b110111111111, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff,
			0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff,
			0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff,
			0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff,
		},
		result,
	)

	result = newResult()
	requireT.True(or(&result))
	requireT.Equal(
		Chunk{
			0b001011111111, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff,
			0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff,
			0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff,
			0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff,
		},
		result,
	)

	result = newResult()
	requireT.False(or(&result))
	requireT.Equal(newResult(), result)
}

func TestORAnd(t *testing.T) {
	t.Parallel()

	requireT := require.New(t)

	l1 := []uint64{0b11, 0b000111110000, 0b001011110000, 0b1, 0b010011110000}
	l2 := []uint64{0b11, 0b001011110000, 0b010011110000, 0b1, 0b100011110000, 0b1, 0b001011110000}
	l3 := []uint64{0b11, 0b010011110000, 0b100011110000, 0b1, 0b000111110000}

	or := OR[int](
		newDirectFilter[int](l1),
		newDirectFilter[int](l2),
		newDirectFilter[int](l3),
	).Match(0, IntegrationVariantAND)(0)

	result := newResult()
	requireT.True(or(&result))
	requireT.Equal(
		Chunk{
			0b011110000, 0b11110000, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0,
			0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0,
			0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0,
			0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0,
		},
		result,
	)

	result = newResult()
	requireT.True(or(&result))
	requireT.Equal(
		Chunk{
			0b11110000, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0,
			0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0,
			0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0,
			0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0,
		},
		result,
	)

	result = newResult()
	requireT.True(or(&result))
	requireT.Equal(
		Chunk{
			0b11110000, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0,
			0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0,
			0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0,
			0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0,
		},
		result,
	)

	result = newResult()
	requireT.False(or(&result))
	requireT.Zero(result)
}

func TestORForward1(t *testing.T) {
	t.Parallel()

	requireT := require.New(t)

	l1 := []uint64{0b11, 0b0001, 0b0010, 0b1, 0b0100}
	l2 := []uint64{0b11, 0b0010, 0b0100, 0b1, 0b1000, 0b1, 0b0010}
	l3 := []uint64{0b11, 0b0100, 0b1000, 0b1, 0b0001}

	or := OR[int](
		newDirectFilter[int](l1),
		newDirectFilter[int](l2),
		newDirectFilter[int](l3),
	).Match(0, IntegrationVariantDirect)(1)
	result := newResult()

	requireT.True(or(&result))
	requireT.Equal(
		Chunk{
			0b1101, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0,
			0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0,
			0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0,
			0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0,
		},
		result,
	)

	requireT.True(or(&result))
	requireT.Equal(
		Chunk{
			0b0010, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0,
			0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0,
			0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0,
			0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0,
		},
		result,
	)

	requireT.False(or(&result))
	requireT.Zero(result)
}

func TestORForward2(t *testing.T) {
	t.Parallel()

	requireT := require.New(t)

	l1 := []uint64{0b11, 0b0001, 0b0010, 0b1, 0b0100}
	l2 := []uint64{0b11, 0b0010, 0b0100, 0b1, 0b1000, 0b1, 0b0010}
	l3 := []uint64{0b11, 0b0100, 0b1000, 0b1, 0b0001}

	or := OR[int](
		newDirectFilter[int](l1),
		newDirectFilter[int](l2),
		newDirectFilter[int](l3),
	).Match(0, IntegrationVariantDirect)(2)
	result := newResult()

	requireT.True(or(&result))
	requireT.Equal(
		Chunk{
			0b0010, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0,
			0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0,
			0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0,
			0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0,
		},
		result,
	)

	requireT.False(or(&result))
	requireT.Zero(result)
}

func TestORForward3(t *testing.T) {
	t.Parallel()

	requireT := require.New(t)

	l1 := []uint64{0b11, 0b0001, 0b0010, 0b1, 0b0100}
	l2 := []uint64{0b11, 0b0010, 0b0100, 0b1, 0b1000, 0b1, 0b0010}
	l3 := []uint64{0b11, 0b0100, 0b1000, 0b1, 0b0001}

	or := OR[int](
		newDirectFilter[int](l1),
		newDirectFilter[int](l2),
		newDirectFilter[int](l3),
	).Match(0, IntegrationVariantDirect)(3)
	result := newResult()

	requireT.False(or(&result))
	requireT.Zero(result)
}

func TestANDDirect(t *testing.T) {
	t.Parallel()

	requireT := require.New(t)

	l1 := []uint64{0b11, 0b1110, 0b1101, 0b1, 0b1011}
	l2 := []uint64{0b11, 0b1101, 0b1011, 0b1, 0b0111, 0b1, 0b1101}
	l3 := []uint64{0b11, 0b1011, 0b0111, 0b1, 0b1110}

	and := AND[int](
		newDirectFilter[int](l1),
		newDirectFilter[int](l2),
		newDirectFilter[int](l3),
	).Match(0, IntegrationVariantDirect)(0)

	result := newResult()
	requireT.True(and(&result))
	requireT.Equal(
		Chunk{
			0b1000, 0b0001, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0,
			0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0,
			0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0,
			0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0,
		},
		result,
	)

	result = newResult()
	requireT.True(and(&result))
	requireT.Equal(
		Chunk{
			0b0010, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0,
			0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0,
			0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0,
			0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0,
		},
		result,
	)

	result = newResult()
	requireT.True(and(&result))
	requireT.Zero(result)

	result = newResult()
	requireT.False(and(&result))
	requireT.Zero(result)
}

func TestANDAnd(t *testing.T) {
	t.Parallel()

	requireT := require.New(t)

	l1 := []uint64{0b11, 0b11100000, 0b11010000, 0b1, 0b10110000}
	l2 := []uint64{0b11, 0b11010000, 0b10110000, 0b1, 0b01110000, 0b1, 0b11010000}
	l3 := []uint64{0b11, 0b10110000, 0b01110000, 0b1, 0b11100000}

	and := AND[int](
		newDirectFilter[int](l1),
		newDirectFilter[int](l2),
		newDirectFilter[int](l3),
	).Match(0, IntegrationVariantAND)(0)

	result := newResult()
	requireT.True(and(&result))
	requireT.Equal(
		Chunk{
			0b10000000, 0b00010000, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0,
			0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0,
			0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0,
			0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0,
		},
		result,
	)

	result = newResult()
	requireT.True(and(&result))
	requireT.Equal(
		Chunk{
			0b00100000, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0,
			0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0,
			0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0,
			0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0,
		},
		result,
	)

	result = newResult()
	requireT.True(and(&result))
	requireT.Zero(result)

	result = newResult()
	requireT.False(and(&result))
	requireT.Zero(result)
}

func TestANDOr(t *testing.T) {
	t.Parallel()

	requireT := require.New(t)

	l1 := []uint64{0b11, 0b111000000000, 0b110100000000, 0b1, 0b101100000000}
	l2 := []uint64{0b11, 0b110100000000, 0b101100000000, 0b1, 0b011100000000, 0b1, 0b110100000000}
	l3 := []uint64{0b11, 0b101100000000, 0b011100000000, 0b1, 0b111000000000}

	and := AND[int](
		newDirectFilter[int](l1),
		newDirectFilter[int](l2),
		newDirectFilter[int](l3),
	).Match(0, IntegrationVariantOR)(0)

	result := newResult()
	requireT.True(and(&result))
	requireT.Equal(
		Chunk{
			0b100011111111, 0b000111111111, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff,
			0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff,
			0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff,
			0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff,
		},
		result,
	)

	result = newResult()
	requireT.True(and(&result))
	requireT.Equal(
		Chunk{
			0b001011111111, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff,
			0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff,
			0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff,
			0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff,
		},
		result,
	)

	result = newResult()
	requireT.True(and(&result))
	requireT.Equal(newResult(), result)

	result = newResult()
	requireT.False(and(&result))
	requireT.Equal(newResult(), result)
}

func TestANDForward1(t *testing.T) {
	t.Parallel()

	requireT := require.New(t)

	l1 := []uint64{0b11, 0b1110, 0b1101, 0b1, 0b1011}
	l2 := []uint64{0b11, 0b1101, 0b1011, 0b1, 0b0111, 0b1, 0b1101}
	l3 := []uint64{0b11, 0b1011, 0b0111, 0b1, 0b1110}

	and := AND[int](
		newDirectFilter[int](l1),
		newDirectFilter[int](l2),
		newDirectFilter[int](l3),
	).Match(0, IntegrationVariantDirect)(1)
	result := newResult()

	requireT.True(and(&result))
	requireT.Equal(
		Chunk{
			0b0010, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0,
			0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0,
			0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0,
			0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0,
		},
		result,
	)

	requireT.True(and(&result))
	requireT.Zero(result)

	result = newResult()
	requireT.False(and(&result))
	requireT.Zero(result)
}

func TestANDForward2(t *testing.T) {
	t.Parallel()

	requireT := require.New(t)

	l1 := []uint64{0b11, 0b1110, 0b1101, 0b1, 0b1011}
	l2 := []uint64{0b11, 0b1101, 0b1011, 0b1, 0b0111, 0b1, 0b1101}
	l3 := []uint64{0b11, 0b1011, 0b0111, 0b1, 0b1110}

	and := AND[int](
		newDirectFilter[int](l1),
		newDirectFilter[int](l2),
		newDirectFilter[int](l3),
	).Match(0, IntegrationVariantDirect)(2)
	result := newResult()

	requireT.True(and(&result))
	requireT.Zero(result)

	result = newResult()
	requireT.False(and(&result))
	requireT.Zero(result)
}

func TestANDForward3(t *testing.T) {
	t.Parallel()

	requireT := require.New(t)

	l1 := []uint64{0b11, 0b1110, 0b1101, 0b1, 0b1011}
	l2 := []uint64{0b11, 0b1101, 0b1011, 0b1, 0b0111, 0b1, 0b1101}
	l3 := []uint64{0b11, 0b1011, 0b0111, 0b1, 0b1110}

	and := AND[int](
		newDirectFilter[int](l1),
		newDirectFilter[int](l2),
		newDirectFilter[int](l3),
	).Match(0, IntegrationVariantDirect)(3)

	result := newResult()
	requireT.False(and(&result))
	requireT.Zero(result)
}

func TestRepeatANDDirect(t *testing.T) {
	t.Parallel()

	requireT := require.New(t)

	rand := RepeatAND[[]int](
		NewDictionaryFilter[[]int, int](func(o []int) []int {
			return o
		}, ORLabels),
	)

	rand.Add([][]int{{1, 2, 3, 4}})
	rand.Add([][]int{{2, 3, 4, 5}})
	rand.Add([][]int{{3, 4, 5, 6}})
	rand.Add([][]int{{4, 5, 6, 7}})

	result := Chunk{0b0101}
	it := rand.Match([][]int{
		{1},
	}, IntegrationVariantDirect)(0)
	requireT.True(it(&result))
	requireT.Equal(Chunk{0b0001}, result)

	result = Chunk{0b0101}
	it = rand.Match([][]int{
		{2},
	}, IntegrationVariantDirect)(0)
	requireT.True(it(&result))
	requireT.Equal(Chunk{0b0011}, result)

	result = Chunk{0b0101}
	it = rand.Match([][]int{
		{3},
	}, IntegrationVariantDirect)(0)
	requireT.True(it(&result))
	requireT.Equal(Chunk{0b0111}, result)

	result = Chunk{0b0101}
	it = rand.Match([][]int{
		{4},
	}, IntegrationVariantDirect)(0)
	requireT.True(it(&result))
	requireT.Equal(Chunk{0b1111}, result)

	result = Chunk{0b0101}
	it = rand.Match([][]int{
		{5},
	}, IntegrationVariantDirect)(0)
	requireT.True(it(&result))
	requireT.Equal(Chunk{0b1110}, result)

	result = Chunk{0b0101}
	it = rand.Match([][]int{
		{6},
	}, IntegrationVariantDirect)(0)
	requireT.True(it(&result))
	requireT.Equal(Chunk{0b1100}, result)

	result = Chunk{0b0101}
	it = rand.Match([][]int{
		{7},
	}, IntegrationVariantDirect)(0)
	requireT.True(it(&result))
	requireT.Equal(Chunk{0b1000}, result)

	// ===============

	result = Chunk{0b0101}
	it = rand.Match([][]int{
		{1, 2},
	}, IntegrationVariantDirect)(0)
	requireT.True(it(&result))
	requireT.Equal(Chunk{0b0011}, result)

	result = Chunk{0b0101}
	it = rand.Match([][]int{
		{2, 3},
	}, IntegrationVariantDirect)(0)
	requireT.True(it(&result))
	requireT.Equal(Chunk{0b0111}, result)

	result = Chunk{0b0101}
	it = rand.Match([][]int{
		{3, 4},
	}, IntegrationVariantDirect)(0)
	requireT.True(it(&result))
	requireT.Equal(Chunk{0b1111}, result)

	result = Chunk{0b0101}
	it = rand.Match([][]int{
		{4, 5},
	}, IntegrationVariantDirect)(0)
	requireT.True(it(&result))
	requireT.Equal(Chunk{0b1111}, result)

	result = Chunk{0b0101}
	it = rand.Match([][]int{
		{5, 6},
	}, IntegrationVariantDirect)(0)
	requireT.True(it(&result))
	requireT.Equal(Chunk{0b1110}, result)

	result = Chunk{0b0101}
	it = rand.Match([][]int{
		{6, 7},
	}, IntegrationVariantDirect)(0)
	requireT.True(it(&result))
	requireT.Equal(Chunk{0b1100}, result)

	result = Chunk{0b0101}
	it = rand.Match([][]int{
		{7, 8},
	}, IntegrationVariantDirect)(0)
	requireT.True(it(&result))
	requireT.Equal(Chunk{0b1000}, result)

	// ===============

	result = Chunk{0b0101}
	it = rand.Match([][]int{
		{1, 2},
		{1},
	}, IntegrationVariantDirect)(0)
	requireT.True(it(&result))
	requireT.Equal(Chunk{0b0001}, result)

	result = Chunk{0b0101}
	it = rand.Match([][]int{
		{2, 3},
		{2},
	}, IntegrationVariantDirect)(0)
	requireT.True(it(&result))
	requireT.Equal(Chunk{0b0011}, result)

	result = Chunk{0b0101}
	it = rand.Match([][]int{
		{3, 4},
		{3},
	}, IntegrationVariantDirect)(0)
	requireT.True(it(&result))
	requireT.Equal(Chunk{0b0111}, result)

	result = Chunk{0b0101}
	it = rand.Match([][]int{
		{4, 5},
		{4},
	}, IntegrationVariantDirect)(0)
	requireT.True(it(&result))
	requireT.Equal(Chunk{0b1111}, result)

	result = Chunk{0b0101}
	it = rand.Match([][]int{
		{5, 6},
		{5},
	}, IntegrationVariantDirect)(0)
	requireT.True(it(&result))
	requireT.Equal(Chunk{0b1110}, result)

	result = Chunk{0b0101}
	it = rand.Match([][]int{
		{6, 7},
		{6},
	}, IntegrationVariantDirect)(0)
	requireT.True(it(&result))
	requireT.Equal(Chunk{0b1100}, result)

	result = Chunk{0b0101}
	it = rand.Match([][]int{
		{7, 8},
		{7},
	}, IntegrationVariantDirect)(0)
	requireT.True(it(&result))
	requireT.Equal(Chunk{0b1000}, result)
}

func TestRepeatANDAnd(t *testing.T) {
	t.Parallel()

	requireT := require.New(t)

	rand := RepeatAND[[]int](
		NewDictionaryFilter[[]int, int](func(o []int) []int {
			return o
		}, ORLabels),
	)

	rand.Add([][]int{{1, 2, 3, 4}})
	rand.Add([][]int{{2, 3, 4, 5}})
	rand.Add([][]int{{3, 4, 5, 6}})
	rand.Add([][]int{{4, 5, 6, 7}})

	result := Chunk{0b0101}
	it := rand.Match([][]int{
		{1},
	}, IntegrationVariantAND)(0)
	requireT.True(it(&result))
	requireT.Equal(Chunk{0b0001}, result)

	result = Chunk{0b0101}
	it = rand.Match([][]int{
		{2},
	}, IntegrationVariantAND)(0)
	requireT.True(it(&result))
	requireT.Equal(Chunk{0b0001}, result)

	result = Chunk{0b0101}
	it = rand.Match([][]int{
		{3},
	}, IntegrationVariantAND)(0)
	requireT.True(it(&result))
	requireT.Equal(Chunk{0b0101}, result)

	result = Chunk{0b0101}
	it = rand.Match([][]int{
		{4},
	}, IntegrationVariantAND)(0)
	requireT.True(it(&result))
	requireT.Equal(Chunk{0b0101}, result)

	result = Chunk{0b0101}
	it = rand.Match([][]int{
		{5},
	}, IntegrationVariantAND)(0)
	requireT.True(it(&result))
	requireT.Equal(Chunk{0b0100}, result)

	result = Chunk{0b0101}
	it = rand.Match([][]int{
		{6},
	}, IntegrationVariantAND)(0)
	requireT.True(it(&result))
	requireT.Equal(Chunk{0b0100}, result)

	result = Chunk{0b0101}
	it = rand.Match([][]int{
		{7},
	}, IntegrationVariantAND)(0)
	requireT.True(it(&result))
	requireT.Equal(Chunk{0b0000}, result)

	// ===============

	result = Chunk{0b0101}
	it = rand.Match([][]int{
		{1, 2},
	}, IntegrationVariantAND)(0)
	requireT.True(it(&result))
	requireT.Equal(Chunk{0b0001}, result)

	result = Chunk{0b0101}
	it = rand.Match([][]int{
		{2, 3},
	}, IntegrationVariantAND)(0)
	requireT.True(it(&result))
	requireT.Equal(Chunk{0b0101}, result)

	result = Chunk{0b0101}
	it = rand.Match([][]int{
		{3, 4},
	}, IntegrationVariantAND)(0)
	requireT.True(it(&result))
	requireT.Equal(Chunk{0b0101}, result)

	result = Chunk{0b0101}
	it = rand.Match([][]int{
		{4, 5},
	}, IntegrationVariantAND)(0)
	requireT.True(it(&result))
	requireT.Equal(Chunk{0b0101}, result)

	result = Chunk{0b0101}
	it = rand.Match([][]int{
		{5, 6},
	}, IntegrationVariantAND)(0)
	requireT.True(it(&result))
	requireT.Equal(Chunk{0b0100}, result)

	result = Chunk{0b0101}
	it = rand.Match([][]int{
		{6, 7},
	}, IntegrationVariantAND)(0)
	requireT.True(it(&result))
	requireT.Equal(Chunk{0b0100}, result)

	result = Chunk{0b0101}
	it = rand.Match([][]int{
		{7, 8},
	}, IntegrationVariantAND)(0)
	requireT.True(it(&result))
	requireT.Equal(Chunk{0b0000}, result)

	// ===============

	result = Chunk{0b0101}
	it = rand.Match([][]int{
		{1, 2},
		{1},
	}, IntegrationVariantAND)(0)
	requireT.True(it(&result))
	requireT.Equal(Chunk{0b0001}, result)

	result = Chunk{0b0101}
	it = rand.Match([][]int{
		{2, 3},
		{2},
	}, IntegrationVariantAND)(0)
	requireT.True(it(&result))
	requireT.Equal(Chunk{0b0001}, result)

	result = Chunk{0b0101}
	it = rand.Match([][]int{
		{3, 4},
		{3},
	}, IntegrationVariantAND)(0)
	requireT.True(it(&result))
	requireT.Equal(Chunk{0b0101}, result)

	result = Chunk{0b0101}
	it = rand.Match([][]int{
		{4, 5},
		{4},
	}, IntegrationVariantAND)(0)
	requireT.True(it(&result))
	requireT.Equal(Chunk{0b0101}, result)

	result = Chunk{0b0101}
	it = rand.Match([][]int{
		{5, 6},
		{5},
	}, IntegrationVariantAND)(0)
	requireT.True(it(&result))
	requireT.Equal(Chunk{0b0100}, result)

	result = Chunk{0b0101}
	it = rand.Match([][]int{
		{6, 7},
		{6},
	}, IntegrationVariantAND)(0)
	requireT.True(it(&result))
	requireT.Equal(Chunk{0b0100}, result)

	result = Chunk{0b0101}
	it = rand.Match([][]int{
		{7, 8},
		{7},
	}, IntegrationVariantAND)(0)
	requireT.True(it(&result))
	requireT.Equal(Chunk{0b0000}, result)
}

func TestRepeatANDOr(t *testing.T) {
	t.Parallel()

	requireT := require.New(t)

	rand := RepeatAND[[]int](
		NewDictionaryFilter[[]int, int](func(o []int) []int {
			return o
		}, ORLabels),
	)

	rand.Add([][]int{{1, 2, 3, 4}})
	rand.Add([][]int{{2, 3, 4, 5}})
	rand.Add([][]int{{3, 4, 5, 6}})
	rand.Add([][]int{{4, 5, 6, 7}})

	result := Chunk{0b0101}
	it := rand.Match([][]int{
		{1},
	}, IntegrationVariantOR)(0)
	requireT.True(it(&result))
	requireT.Equal(Chunk{0b0101}, result)

	result = Chunk{0b0101}
	it = rand.Match([][]int{
		{2},
	}, IntegrationVariantOR)(0)
	requireT.True(it(&result))
	requireT.Equal(Chunk{0b0111}, result)

	result = Chunk{0b0101}
	it = rand.Match([][]int{
		{3},
	}, IntegrationVariantOR)(0)
	requireT.True(it(&result))
	requireT.Equal(Chunk{0b0111}, result)

	result = Chunk{0b0101}
	it = rand.Match([][]int{
		{4},
	}, IntegrationVariantOR)(0)
	requireT.True(it(&result))
	requireT.Equal(Chunk{0b1111}, result)

	result = Chunk{0b0101}
	it = rand.Match([][]int{
		{5},
	}, IntegrationVariantOR)(0)
	requireT.True(it(&result))
	requireT.Equal(Chunk{0b1111}, result)

	result = Chunk{0b0101}
	it = rand.Match([][]int{
		{6},
	}, IntegrationVariantOR)(0)
	requireT.True(it(&result))
	requireT.Equal(Chunk{0b1101}, result)

	result = Chunk{0b0101}
	it = rand.Match([][]int{
		{7},
	}, IntegrationVariantOR)(0)
	requireT.True(it(&result))
	requireT.Equal(Chunk{0b1101}, result)

	// ===============

	result = Chunk{0b0101}
	it = rand.Match([][]int{
		{1, 2},
	}, IntegrationVariantOR)(0)
	requireT.True(it(&result))
	requireT.Equal(Chunk{0b0111}, result)

	result = Chunk{0b0101}
	it = rand.Match([][]int{
		{2, 3},
	}, IntegrationVariantOR)(0)
	requireT.True(it(&result))
	requireT.Equal(Chunk{0b0111}, result)

	result = Chunk{0b0101}
	it = rand.Match([][]int{
		{3, 4},
	}, IntegrationVariantOR)(0)
	requireT.True(it(&result))
	requireT.Equal(Chunk{0b1111}, result)

	result = Chunk{0b0101}
	it = rand.Match([][]int{
		{4, 5},
	}, IntegrationVariantOR)(0)
	requireT.True(it(&result))
	requireT.Equal(Chunk{0b1111}, result)

	result = Chunk{0b0101}
	it = rand.Match([][]int{
		{5, 6},
	}, IntegrationVariantOR)(0)
	requireT.True(it(&result))
	requireT.Equal(Chunk{0b1111}, result)

	result = Chunk{0b0101}
	it = rand.Match([][]int{
		{6, 7},
	}, IntegrationVariantOR)(0)
	requireT.True(it(&result))
	requireT.Equal(Chunk{0b1101}, result)

	result = Chunk{0b0101}
	it = rand.Match([][]int{
		{7, 8},
	}, IntegrationVariantOR)(0)
	requireT.True(it(&result))
	requireT.Equal(Chunk{0b1101}, result)

	// ===============

	result = Chunk{0b0101}
	it = rand.Match([][]int{
		{1, 2},
		{1},
	}, IntegrationVariantOR)(0)
	requireT.True(it(&result))
	requireT.Equal(Chunk{0b0101}, result)

	result = Chunk{0b0101}
	it = rand.Match([][]int{
		{2, 3},
		{2},
	}, IntegrationVariantOR)(0)
	requireT.True(it(&result))
	requireT.Equal(Chunk{0b0111}, result)

	result = Chunk{0b0101}
	it = rand.Match([][]int{
		{3, 4},
		{3},
	}, IntegrationVariantOR)(0)
	requireT.True(it(&result))
	requireT.Equal(Chunk{0b0111}, result)

	result = Chunk{0b0101}
	it = rand.Match([][]int{
		{4, 5},
		{4},
	}, IntegrationVariantOR)(0)
	requireT.True(it(&result))
	requireT.Equal(Chunk{0b1111}, result)

	result = Chunk{0b0101}
	it = rand.Match([][]int{
		{5, 6},
		{5},
	}, IntegrationVariantOR)(0)
	requireT.True(it(&result))
	requireT.Equal(Chunk{0b1111}, result)

	result = Chunk{0b0101}
	it = rand.Match([][]int{
		{6, 7},
		{6},
	}, IntegrationVariantOR)(0)
	requireT.True(it(&result))
	requireT.Equal(Chunk{0b1101}, result)

	result = Chunk{0b0101}
	it = rand.Match([][]int{
		{7, 8},
		{7},
	}, IntegrationVariantOR)(0)
	requireT.True(it(&result))
	requireT.Equal(Chunk{0b1101}, result)
}

var _ Filter[struct{}] = &directFilter[struct{}]{}

type directFilter[T any] struct {
	labels []uint64
}

func newDirectFilter[T any](labels []uint64) Filter[T] {
	return &directFilter[T]{
		labels: labels,
	}
}

func (d *directFilter[T]) Add(o T) {

}

func (d *directFilter[T]) Match(o T, iv IntegrationVariant) LabelSourceFactory {
	return Direct(iv, d.labels)
}
