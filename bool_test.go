package eclipse

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestBool(t *testing.T) {
	t.Parallel()

	requireT := require.New(t)

	m := NewMatcher(
		NewBoolFilter[int](func(v int) bool {
			return v%2 == 0
		}),
	)

	for i := range 10 {
		m.Add(i)
	}

	it := m.Match(1, 0)
	requireT.Nil(it)

	it = m.Match(0, 0)
	requireT.NotNil(it)

	i, ok := it()
	requireT.True(ok)
	requireT.EqualValues(0, i)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(2, i)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(4, i)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(6, i)

	i, ok = it()
	requireT.True(ok)
	requireT.EqualValues(8, i)

	_, ok = it()
	requireT.False(ok)
}
