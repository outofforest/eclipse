package eclipse

import (
	"slices"

	"github.com/pkg/errors"
)

const numOfBits = 64

type encoder struct {
	labels     []uint64
	numOfMasks uint64
	numOfItems uint64
	numOfBits  uint64
	maskIndex  uint64
}

func newEncoder() *encoder {
	return &encoder{}
}

func (e *encoder) Labels() []uint64 {
	return e.labels
}

func (e *encoder) Set(index uint64) {
	if index+1 == e.numOfBits {
		return
	}

	if index < e.numOfBits {
		panic(errors.New("index is in the past"))
	}
	itemIndex := index / numOfBits
	bitIndex := index % numOfBits
	maskIndex := itemIndex / numOfBits
	if maskIndex >= e.numOfMasks {
		for range maskIndex - e.numOfMasks + 1 {
			e.labels = append(e.labels, 0)
		}
		e.numOfMasks = maskIndex + 1
		e.maskIndex = uint64(len(e.labels) - 1)
	}
	if itemIndex >= e.numOfItems {
		e.labels = append(e.labels, 1<<bitIndex)
		e.labels[e.maskIndex] |= 1 << (itemIndex % numOfBits)
		e.numOfItems = itemIndex + 1
	} else {
		e.labels[len(e.labels)-1] |= 1 << bitIndex
	}
	e.numOfBits = index + 1
}

func (e *encoder) Clone() *encoder {
	return &encoder{
		labels:     slices.Clone(e.labels),
		numOfMasks: e.numOfMasks,
		numOfItems: e.numOfItems,
		numOfBits:  e.numOfBits,
		maskIndex:  e.maskIndex,
	}
}
