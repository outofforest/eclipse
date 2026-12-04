package eclipse

import (
	"fmt"
	"io"
	mathrand "math/rand"
	"testing"
)

const (
	numOfRecords = 2000000
	density      = 5
)

func BenchmarkReference64(b *testing.B) {
	l1 := [(numOfRecords + numOfBits - 1) / numOfBits]uint64{}
	l2 := [(numOfRecords + numOfBits - 1) / numOfBits]uint64{}

	for i := range cap(l1) {
		l1[i] = mathrand.Uint64()
		l2[i] = mathrand.Uint64()
	}

	var r uint64
	b.ResetTimer()
	for range b.N {
		for i, l := range l1 {
			r = l & l2[i]
		}
	}
	b.StopTimer()

	_, _ = fmt.Fprint(io.Discard, r)
}

func BenchmarkAND(b *testing.B) {
	l1 := createLabels()
	l2 := createLabels()

	numberOfItems := (numOfRecords + numOfBits - 1) / numOfBits
	numberOfChunks := (numberOfItems + numOfBits - 1) / numOfBits

	r := make([]uint64, numOfBits)

	b.ResetTimer()
	for range b.N {
		and := AND(0, l1, l2)
		for range numberOfChunks {
			and(r)
		}
	}
	b.StopTimer()

	_, _ = fmt.Fprint(io.Discard, r)
}

func BenchmarkOR(b *testing.B) {
	l1 := createLabels()
	l2 := createLabels()

	numberOfItems := (numOfRecords + numOfBits - 1) / numOfBits
	numberOfChunks := (numberOfItems + numOfBits - 1) / numOfBits

	r := make([]uint64, numOfBits)

	b.ResetTimer()
	for range b.N {
		or := OR(0, l1, l2)
		for range numberOfChunks {
			or(r)
		}
	}
	b.StopTimer()

	_, _ = fmt.Fprint(io.Discard, r)
}

func BenchmarkCombined(b *testing.B) {
	l1 := createLabels()
	l2 := createLabels()
	l3 := createLabels()
	l4 := createLabels()
	l5 := createLabels()
	l6 := createLabels()
	l7 := createLabels()
	l8 := createLabels()
	l9 := createLabels()

	numberOfItems := (numOfRecords + numOfBits - 1) / numOfBits
	numberOfChunks := (numberOfItems + numOfBits - 1) / numOfBits

	r := make([]uint64, numOfBits)

	b.ResetTimer()
	for range b.N {
		filter := Combine(
			OR(0, l1, l2, l3),
			OR(0, l4, l5),
			OR(0, l6, l7),
			AND(0, l8, l9),
		)
		for range numberOfChunks {
			filter(r)
		}
	}
	b.StopTimer()

	_, _ = fmt.Fprint(io.Discard, r)
}

func BenchmarkMatcher(b *testing.B) {
	m := NewMatcher(
		NewBoolFilter[int](func(v int) bool {
			return v%100 == 0
		}),
	)

	for i := range numOfRecords {
		m.Add(i)
	}

	itf := m.Match(0)

	b.ResetTimer()
	for range b.N {
		it := itf(0)
		for {
			_, ok := it()
			if !ok {
				break
			}
		}
	}
	b.StopTimer()
}

func BenchmarkLabelEncoding(b *testing.B) {
	indices := make([]uint64, 0, numOfRecords)
	for i := range uint64(cap(indices)) {
		if mathrand.Intn(100) < density {
			indices = append(indices, i)
		}
	}

	b.ResetTimer()
	for range b.N {
		e := newEncoder()
		for _, i := range indices {
			e.Set(i)
		}
	}
	b.StopTimer()
}

func createLabels() []uint64 {
	e := newEncoder()
	for i := range uint64(numOfRecords) {
		if mathrand.Intn(100) < density {
			e.Set(i)
		}
	}
	return e.Labels()
}
