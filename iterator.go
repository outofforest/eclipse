package eclipse

import (
	"math"
	"math/bits"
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

func (it *iterator) Forward(chunks uint64) {
	it.index = 0
	for i := uint64(0); i < chunks && it.index < len(it.labels); i++ {
		mask := it.labels[it.index]
		it.index += bits.OnesCount64(mask) + 1
	}
}

func (it *iterator) Next(result []uint64) bool {
	if it.index >= len(it.labels) {
		clear(result)
		return false
	}
	mask := it.labels[it.index]
	it.index++

	switch mask {
	case 0:
		clear(result)
		return true
	case math.MaxUint64:
		for i := range numOfBits {
			result[i] = it.labels[it.index]
			it.index++
		}
		return true
	default:
		for i := range numOfBits {
			if mask&(1<<i) == 0 {
				result[i] = 0
			} else {
				result[i] = it.labels[it.index]
				it.index++
			}
		}
		return true
	}
}

func (it *iterator) Or(result []uint64) bool {
	if it.index >= len(it.labels) {
		return false
	}
	mask := it.labels[it.index]
	it.index++

	switch mask {
	case 0:
		return true
	case math.MaxUint64:
		for i := range numOfBits {
			result[i] |= it.labels[it.index]
			it.index++
		}
		return true
	default:
		for i := range numOfBits {
			if mask&(1<<i) != 0 {
				result[i] |= it.labels[it.index]
				it.index++
			}
		}
		return true
	}
}

func (it *iterator) And(result []uint64) bool {
	if it.index >= len(it.labels) {
		clear(result)
		return false
	}
	mask := it.labels[it.index]
	it.index++

	switch mask {
	case 0:
		clear(result)
		return true
	case math.MaxUint64:
		for i := range numOfBits {
			result[i] &= it.labels[it.index]
			it.index++
		}
		return true
	default:
		for i := range numOfBits {
			if mask&(1<<i) == 0 {
				result[i] = 0
			} else {
				result[i] &= it.labels[it.index]
				it.index++
			}
		}
		return true
	}
}
