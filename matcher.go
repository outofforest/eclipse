package eclipse

// Filter provides bit filter for specific criterion.
type Filter[T any] interface {
	Add(o T)
	Match(o T, iv IntegrationVariant, startIndex uint64) LabelSource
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

type (
	// IteratorFunc defines function iterating over matched items.
	IteratorFunc func() (uint64, bool)

	// IteratorFactoryFunc defines function returning iterator starting at provided offset.
	IteratorFactoryFunc func(offset uint64) IteratorFunc
)

// Match finds records matching provided criteria.
func (m *Matcher[T]) Match(o T) IteratorFactoryFunc {
	return func(offset uint64) IteratorFunc {
		startChunkIndex := offset / (numOfBits * numOfBits)
		sources := make([]LabelSource, 0, len(m.filters))

		iv := IntegrationVariantDirect
		for _, f := range m.filters {
			if s := f.Match(o, iv, startChunkIndex); s != nil {
				sources = append(sources, s)
				iv = IntegrationVariantAND
			}
		}

		if len(sources) == 0 {
			return nil
		}

		labels := make([]uint64, numOfBits)
		var initialized bool
		return func() (uint64, bool) {
			for {
				if offset%(numOfBits*numOfBits) == 0 || !initialized {
					initialized = true

					var res bool
					for _, s := range sources {
						res = s(labels) || res
					}
					if !res {
						return 0, false
					}
				}

				l := labels[offset/numOfBits%numOfBits]
				startBit := offset % numOfBits
				for bit := startBit; bit < numOfBits; bit++ {
					mask := uint64(1) << bit
					if mask > l {
						offset += numOfBits - startBit
						break
					}
					if l&mask != 0 {
						offset += bit - startBit + 1
						return offset - 1, true
					}
				}
			}
		}
	}
}
