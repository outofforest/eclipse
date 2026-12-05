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

func (it *iterator) Load(result *Chunk) bool {
	if it.index >= len(it.labels) {
		*result = Chunk{}
		return false
	}
	mask := it.labels[it.index]
	it.index++

	switch mask {
	case 0:
		*result = Chunk{}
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

func (it *iterator) LoadNot(result *Chunk) bool {
	if it.index >= len(it.labels) {
		*result = ones
		return false
	}
	mask := it.labels[it.index]
	it.index++

	switch mask {
	case 0:
		*result = ones
		return true
	case math.MaxUint64:
		for i := range numOfBits {
			result[i] = ^it.labels[it.index]
			it.index++
		}
		return true
	default:
		for i := range numOfBits {
			if mask&(1<<i) == 0 {
				result[i] = math.MaxUint64
			} else {
				result[i] = ^it.labels[it.index]
				it.index++
			}
		}
		return true
	}
}

func (it *iterator) Or(result *Chunk) bool {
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

func (it *iterator) OrNot(result *Chunk) bool {
	if it.index >= len(it.labels) {
		*result = ones
		return false
	}
	mask := it.labels[it.index]
	it.index++

	switch mask {
	case 0:
		*result = ones
		return true
	case math.MaxUint64:
		for i := range numOfBits {
			result[i] |= ^it.labels[it.index]
			it.index++
		}
		return true
	default:
		for i := range numOfBits {
			if mask&(1<<i) == 0 {
				result[i] = math.MaxUint64
			} else {
				result[i] |= ^it.labels[it.index]
				it.index++
			}
		}
		return true
	}
}

func (it *iterator) And(result *Chunk) bool {
	if it.index >= len(it.labels) {
		*result = Chunk{}
		return false
	}
	mask := it.labels[it.index]
	it.index++

	switch mask {
	case 0:
		*result = Chunk{}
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

func (it *iterator) AndNot(result *Chunk) bool {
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
			result[i] &= ^it.labels[it.index]
			it.index++
		}
		return true
	default:
		for i := range numOfBits {
			if mask&(1<<i) != 0 {
				result[i] &= ^it.labels[it.index]
				it.index++
			}
		}
		return true
	}
}

var ones = Chunk{
	math.MaxUint64, math.MaxUint64, math.MaxUint64, math.MaxUint64,
	math.MaxUint64, math.MaxUint64, math.MaxUint64, math.MaxUint64,
	math.MaxUint64, math.MaxUint64, math.MaxUint64, math.MaxUint64,
	math.MaxUint64, math.MaxUint64, math.MaxUint64, math.MaxUint64,
	math.MaxUint64, math.MaxUint64, math.MaxUint64, math.MaxUint64,
	math.MaxUint64, math.MaxUint64, math.MaxUint64, math.MaxUint64,
	math.MaxUint64, math.MaxUint64, math.MaxUint64, math.MaxUint64,
	math.MaxUint64, math.MaxUint64, math.MaxUint64, math.MaxUint64,
	math.MaxUint64, math.MaxUint64, math.MaxUint64, math.MaxUint64,
	math.MaxUint64, math.MaxUint64, math.MaxUint64, math.MaxUint64,
	math.MaxUint64, math.MaxUint64, math.MaxUint64, math.MaxUint64,
	math.MaxUint64, math.MaxUint64, math.MaxUint64, math.MaxUint64,
	math.MaxUint64, math.MaxUint64, math.MaxUint64, math.MaxUint64,
	math.MaxUint64, math.MaxUint64, math.MaxUint64, math.MaxUint64,
	math.MaxUint64, math.MaxUint64, math.MaxUint64, math.MaxUint64,
	math.MaxUint64, math.MaxUint64, math.MaxUint64, math.MaxUint64,
}
