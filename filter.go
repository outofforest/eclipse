package eclipse

import "iter"

// Filter provides bit filter for specific criterion.
type Filter[T any] interface {
	Add(o T)
	Match(o T) LabelSource
}

// Matcher matches records against filters.
type Matcher[T any] struct {
	filters []Filter[T]
}

// NewMatcher creates new matcher.
func NewMatcher[T any](filters ...Filter[T]) *Matcher[T] {
	return &Matcher[T]{
		filters: filters,
	}
}

// Add adds record to filters.
func (m *Matcher[T]) Add(o T) {
	for _, f := range m.filters {
		f.Add(o)
	}
}

// Match finds records matching provided criteria.
func (m *Matcher[T]) Match(o T) iter.Seq[uint64] {
	sources := make([]LabelSource, 0, len(m.filters))
	for _, f := range m.filters {
		if s := f.Match(o); s != nil {
			sources = append(sources, s)
		}
	}
	if len(sources) == 0 {
		return nil
	}

	return func(yield func(uint64) bool) {
		labels := make([]uint64, numOfBits)
		s := Combine(sources...)
		var bitIndex uint64
		for s(labels) {
			for _, l := range labels {
				for j := range uint64(numOfBits) {
					mask := uint64(1) << j
					if mask > l {
						break
					}
					if l&mask != 0 && !yield(bitIndex+j) {
						return
					}
				}
				bitIndex += numOfBits
			}
		}
	}
}
