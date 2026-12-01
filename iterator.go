package eclipse

type iterator struct {
	labels []uint64
	index  int
	result []uint64
}

func newIterator(labels []uint64) *iterator {
	return &iterator{
		labels: labels,
		result: make([]uint64, numOfBits),
	}
}

func (it *iterator) Next() []uint64 {
	if it.index >= len(it.labels) {
		return nil
	}
	mask := it.labels[it.index]
	it.index++
	if mask == 0 {
		return nil
	}
	for i := range numOfBits {
		if mask&(1<<i) == 0 {
			it.result[i] = 0
		} else {
			it.result[i] = it.labels[it.index]
			it.index++
		}
	}
	return it.result
}
