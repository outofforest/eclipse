package eclipse

// Filter provides bit filter for specific criterion.
type Filter[T any] interface {
	Add(o T)
	Match(o T, iv IntegrationVariant) LabelSourceFactory
}

// Matcher matches records against filters.
type Matcher[T any] struct {
	filter Filter[T]
}

// NewMatcher creates new matcher.
func NewMatcher[T any](filter Filter[T]) *Matcher[T] {
	return &Matcher[T]{
		filter: filter,
	}
}

// Add adds record to filters.
func (m *Matcher[T]) Add(o T) {
	m.filter.Add(o)
}

type (
	// IteratorFunc defines function iterating over matched items.
	IteratorFunc func() (uint64, bool)

	// IteratorFactoryFunc defines function returning iterator starting at provided offset.
	IteratorFactoryFunc func(shift, offset uint64) IteratorFunc
)

// Match finds records matching provided criteria.
func (m *Matcher[T]) Match(o T) LabelSourceFactory {
	return m.filter.Match(o, IntegrationVariantDirect)
}

var _ Filter[struct{}] = &or[struct{}]{}

type or[T any] struct {
	filters []Filter[T]
}

// OR creates filter which combines subfilters using OR logic.
func OR[T any](filters ...Filter[T]) Filter[T] {
	return &or[T]{
		filters: filters,
	}
}

func (or *or[T]) Add(o T) {
	for _, f := range or.filters {
		f.Add(o)
	}
}

//nolint:dupl
func (or *or[T]) Match(o T, iv IntegrationVariant) LabelSourceFactory {
	return func(startChunkIndex uint64) LabelSource {
		sources := make([]LabelSource, 0, len(or.filters))

		iv2 := iv
		if iv == IntegrationVariantAND {
			iv2 = IntegrationVariantDirect
		}
		for _, f := range or.filters {
			sf := f.Match(o, iv2)
			if sf != nil {
				if s := sf(startChunkIndex); s != nil {
					sources = append(sources, s)
					iv2 = IntegrationVariantOR
				}
			}
		}

		if len(sources) == 0 {
			return nil
		}

		switch iv {
		case IntegrationVariantDirect, IntegrationVariantOR:
			return func(result *Chunk) bool {
				var res bool
				for _, s := range sources {
					res = s(result) || res
				}
				return res
			}
		case IntegrationVariantAND:
			var buf Chunk
			return func(result *Chunk) bool {
				var res bool
				for _, s := range sources {
					res = s(&buf) || res
				}

				for i, b := range buf {
					(*result)[i] &= b
				}

				return res
			}
		default:
			panic("invalid integration variant")
		}
	}
}

var _ Filter[struct{}] = &and[struct{}]{}

type and[T any] struct {
	filters []Filter[T]
}

// AND creates filter which combines subfilters using AND logic.
func AND[T any](filters ...Filter[T]) Filter[T] {
	return &and[T]{
		filters: filters,
	}
}

func (and *and[T]) Add(o T) {
	for _, f := range and.filters {
		f.Add(o)
	}
}

//nolint:dupl
func (and *and[T]) Match(o T, iv IntegrationVariant) LabelSourceFactory {
	return func(startChunkIndex uint64) LabelSource {
		sources := make([]LabelSource, 0, len(and.filters))

		iv2 := iv
		if iv == IntegrationVariantOR {
			iv2 = IntegrationVariantDirect
		}
		for _, f := range and.filters {
			sf := f.Match(o, iv2)
			if sf != nil {
				if s := sf(startChunkIndex); s != nil {
					sources = append(sources, s)
					iv2 = IntegrationVariantAND
				}
			}
		}

		if len(sources) == 0 {
			return nil
		}

		switch iv {
		case IntegrationVariantDirect, IntegrationVariantAND:
			return func(result *Chunk) bool {
				var res bool
				for _, s := range sources {
					res = s(result) || res
				}
				return res
			}
		case IntegrationVariantOR:
			var buf Chunk
			return func(result *Chunk) bool {
				var res bool
				for _, s := range sources {
					res = s(&buf) || res
				}

				for i, b := range buf {
					(*result)[i] |= b
				}

				return res
			}
		default:
			panic("invalid integration variant")
		}
	}
}

var _ Filter[[]struct{}] = &repeatAnd[struct{}]{}

type repeatAnd[T any] struct {
	filter Filter[T]
}

// RepeatAND creates filter which executes subfilter for each item in slice and combines results using AND logic.
func RepeatAND[T any](filter Filter[T]) Filter[[]T] {
	return &repeatAnd[T]{
		filter: filter,
	}
}

func (ra *repeatAnd[T]) Add(os []T) {
	for _, o := range os {
		ra.filter.Add(o)
	}
}

func (ra *repeatAnd[T]) Match(os []T, iv IntegrationVariant) LabelSourceFactory {
	return func(startChunkIndex uint64) LabelSource {
		sources := make([]LabelSource, 0, len(os))

		iv2 := iv
		if iv == IntegrationVariantOR {
			iv2 = IntegrationVariantDirect
		}
		for _, o := range os {
			sf := ra.filter.Match(o, iv2)
			if sf != nil {
				if s := sf(startChunkIndex); s != nil {
					sources = append(sources, s)
					iv2 = IntegrationVariantAND
				}
			}
		}

		if len(sources) == 0 {
			return nil
		}

		switch iv {
		case IntegrationVariantDirect, IntegrationVariantAND:
			return func(result *Chunk) bool {
				var res bool
				for _, s := range sources {
					res = s(result) || res
				}
				return res
			}
		case IntegrationVariantOR:
			var buf Chunk
			return func(result *Chunk) bool {
				var res bool
				for _, s := range sources {
					res = s(&buf) || res
				}

				for i, b := range buf {
					(*result)[i] |= b
				}

				return res
			}
		default:
			panic("invalid integration variant")
		}
	}
}

// Iterator creates iterator factory iterating over matched indexes.
func Iterator(source LabelSourceFactory) IteratorFactoryFunc {
	return func(shift, offset uint64) IteratorFunc {
		if source == nil {
			return nil
		}

		offset += shift
		startChunkIndex := offset / (numOfBits * numOfBits)

		s := source(startChunkIndex)
		if s == nil {
			return nil
		}

		var labels Chunk
		var initialized bool

		return func() (uint64, bool) {
			for {
				if offset%(numOfBits*numOfBits) == 0 || !initialized {
					initialized = true
					if !s(&labels) {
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
						return offset - shift - 1, true
					}
				}
			}
		}
	}
}
