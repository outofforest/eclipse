package eclipse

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
func (m *Matcher[T]) Match(o T) func() (uint64, bool) {
	sources := make([]LabelSource, 0, len(m.filters))
	for _, f := range m.filters {
		if s := f.Match(o); s != nil {
			sources = append(sources, s)
		}
	}
	if len(sources) == 0 {
		return nil
	}

	s := Combine(sources...)
	labels := make([]uint64, numOfBits)
	var bitIndex uint64
	return func() (uint64, bool) {
		for {
			if bitIndex%(numOfBits*numOfBits) == 0 && !s(labels) {
				return 0, false
			}

			l := labels[bitIndex/numOfBits%numOfBits]
			startBit := bitIndex % numOfBits
			for bit := startBit; bit < numOfBits; bit++ {
				mask := uint64(1) << bit
				if mask > l {
					bitIndex += numOfBits - startBit
					break
				}
				if l&mask != 0 {
					bitIndex += bit - startBit + 1
					return bitIndex - 1, true
				}
			}
		}
	}
}
