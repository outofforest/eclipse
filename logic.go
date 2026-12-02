package eclipse

// LabelSource is a source of labels.
type LabelSource func(result []uint64) bool

// Direct creates label source from label slice.
func Direct(startChunkIndex uint64, labels []uint64) LabelSource {
	it := newIterator(labels)
	it.Forward(startChunkIndex)
	return func(result []uint64) bool {
		return it.Next(result)
	}
}

// OR computes logical OR of labels.
func OR(startChunkIndex uint64, ls ...[]uint64) LabelSource {
	its := make([]*iterator, len(ls))
	for i, l := range ls {
		its[i] = newIterator(l)
		its[i].Forward(startChunkIndex)
	}
	it0 := its[0]
	its = its[1:]
	return func(result []uint64) bool {
		res := it0.Next(result)
		for _, it := range its {
			res = it.Or(result) || res
		}
		return res
	}
}

// AND computes logical AND of labels.
func AND(startChunkIndex uint64, ls ...[]uint64) LabelSource {
	its := make([]*iterator, len(ls))
	for i, l := range ls {
		its[i] = newIterator(l)
		its[i].Forward(startChunkIndex)
	}
	it0 := its[0]
	its = its[1:]
	return func(result []uint64) bool {
		res := it0.Next(result)
		for _, it := range its {
			res = it.And(result) || res
		}
		return res
	}
}

// Combine combines sources.
func Combine(sources ...LabelSource) LabelSource {
	result2 := make([]uint64, numOfBits)
	s0 := sources[0]
	sources = sources[1:]
	return func(result []uint64) bool {
		res := s0(result)
		for _, s := range sources {
			if s(result2) {
				res = true
				for i, r := range result2 {
					result[i] &= r
				}
			} else {
				clear(result)
			}
		}
		return res
	}
}
