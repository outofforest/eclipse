package eclipse

import (
	"math"
)

type iterator struct {
	labels []uint64
	index  int
}

func newIterator(labels []uint64) *iterator {
	return &iterator{
		labels: labels,
	}
}

func (it *iterator) Next(result []uint64) {
	if it.index >= len(it.labels) {
		clear(result)
		return
	}
	mask := it.labels[it.index]
	it.index++

	switch mask {
	case 0:
		clear(result)
	case math.MaxUint64:
		for i := range numOfBits {
			result[i] = it.labels[it.index]
			it.index++
		}
	default:
		for i := range numOfBits {
			if mask&(1<<i) == 0 {
				result[i] = 0
			} else {
				result[i] = it.labels[it.index]
				it.index++
			}
		}
	}
}

func (it *iterator) Or(result []uint64) {
	if it.index >= len(it.labels) {
		return
	}
	mask := it.labels[it.index]
	it.index++

	switch mask {
	case 0:
	case math.MaxUint64:
		for i := range numOfBits {
			result[i] |= it.labels[it.index]
			it.index++
		}
	default:
		for i := range numOfBits {
			if mask&(1<<i) != 0 {
				result[i] |= it.labels[it.index]
				it.index++
			}
		}
	}
}
