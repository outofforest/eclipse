package eclipse

// Filter provides bit filter for specific criterion.
type Filter[T any] interface {
	Add(o T)
	Match(o T, startIndex uint64) LabelSource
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
func (m *Matcher[T]) Match(o T, index uint64) func() (uint64, bool) {
	startChunkIndex := index / (numOfBits * numOfBits)
	sources := make([]LabelSource, 0, len(m.filters))
	for _, f := range m.filters {
		if s := f.Match(o, startChunkIndex); s != nil {
			sources = append(sources, s)
		}
	}

	var s LabelSource
	switch len(sources) {
	case 0:
		return nil
	case 1:
		s = sources[0]
	default:
		s = Combine(sources...)
	}

	labels := make([]uint64, numOfBits)
	var initialized bool
	return func() (uint64, bool) {
		for {
			if index%(numOfBits*numOfBits) == 0 || !initialized {
				initialized = true
				if !s(labels) {
					return 0, false
				}
			}

			l := labels[index/numOfBits%numOfBits]
			startBit := index % numOfBits
			for bit := startBit; bit < numOfBits; bit++ {
				mask := uint64(1) << bit
				if mask > l {
					index += numOfBits - startBit
					break
				}
				if l&mask != 0 {
					index += bit - startBit + 1
					return index - 1, true
				}
			}
		}
	}
}
