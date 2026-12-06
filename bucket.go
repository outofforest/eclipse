package eclipse

import "sort"

// ValueRangeFunc is the function returning range of value.
type ValueRangeFunc[T any, U Bucketable] func(o T) *Range[U]

// Range defines range of value.
type Range[T Bucketable] struct {
	From T
	To   T
}

// Covers returns true if r2 is fully in the range r.
func (r Range[T]) Covers(value T) bool {
	return value >= r.From && value <= r.To
}

// FromTo produces range based on from and to boundaries.
func FromTo[U Bucketable](from, to U) Range[U] {
	return Range[U]{From: from, To: to}
}

// Point produces range containing single exact value.
func Point[U Bucketable](v U) Range[U] {
	return FromTo[U](v, v)
}

// Bucketable represents types which might be used in bucket.
type Bucketable interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 | ~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr | ~float32 | ~float64
}

var _ Filter[struct{}] = &bucketFilter[struct{}, int]{}

type bucket[U Bucketable] struct {
	from    U
	encoder *encoder
}

type bucketFilter[T any, U Bucketable] struct {
	step           U
	valueRangeFunc ValueRangeFunc[T, U]
	buckets        []bucket[U]
	index          uint64
}

// NewBucketFilter creates new bucket filter.
func NewBucketFilter[T any, U Bucketable](
	step U,
	valueRangeFunc ValueRangeFunc[T, U],
) Filter[T] {
	return &bucketFilter[T, U]{
		step:           step,
		valueRangeFunc: valueRangeFunc,
	}
}

func (b *bucketFilter[T, U]) Add(o T) {
	value := b.valueRangeFunc(o)
	if value == nil {
		return
	}

	from := U(uint64(value.From/b.step)) * b.step
	i := sort.Search(len(b.buckets), func(i int) bool {
		return b.buckets[i].from >= from
	})

	switch {
	case i == len(b.buckets):
		if i == 0 {
			b.buckets = append(b.buckets, bucket[U]{
				from:    from,
				encoder: newEncoder(),
			})
		} else {
			b.buckets = append(b.buckets, bucket[U]{
				from:    from,
				encoder: b.buckets[i-1].encoder.Clone(),
			})
		}
	case b.buckets[i].from > from:
		b.buckets = append(b.buckets, bucket[U]{})
		copy(b.buckets[i+1:], b.buckets[i:])

		if i == 0 {
			b.buckets[i] = bucket[U]{
				from:    from,
				encoder: newEncoder(),
			}
		} else {
			b.buckets[i] = bucket[U]{
				from:    from,
				encoder: b.buckets[i-1].encoder.Clone(),
			}
		}
	}

	for _, bucket := range b.buckets[i:] {
		bucket.encoder.Set(b.index)
	}

	b.index++
}

func (b *bucketFilter[T, U]) Match(o T, iv IntegrationVariant, startChunkIndex uint64) LabelSource {
	value := b.valueRangeFunc(o)
	if value == nil {
		return nil
	}
	from := U(uint64(value.From/b.step)) * b.step
	iStart := sort.Search(len(b.buckets), func(i int) bool {
		return b.buckets[i].from >= from
	})
	if iStart == len(b.buckets) || b.buckets[iStart].from > value.To {
		return Direct(startChunkIndex, iv, []uint64{})
	}

	iEnd := iStart + 1
	for ; iEnd < len(b.buckets) && b.buckets[iEnd].from <= value.To; iEnd++ {
	}

	switch {
	case iStart == 0 && iEnd == len(b.buckets):
		return nil
	case iStart == 0:
		return Direct(startChunkIndex, iv, b.buckets[iEnd-1].encoder.Labels())
	default:
		return ANDNOTLabels(startChunkIndex, iv, b.buckets[iEnd-1].encoder.Labels(), b.buckets[iStart-1].encoder.Labels())
	}
}
