package eclipse

type iterator struct {
	labels []uint64
	index  int
}

func newIterator(labels []uint64) *iterator {
	return &iterator{
		labels: labels,
	}
}

func (it *iterator) Next(result []uint64) bool {
	if it.index >= len(it.labels) {
		return false
	}
	mask := it.labels[it.index]
	it.index++
	if mask == 0 {
		return false
	}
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
