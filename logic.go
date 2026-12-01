package eclipse

// LabelSource is a source of labels.
type LabelSource func(result []uint64)

// Direct creates label source from label slice.
func Direct(labels []uint64) LabelSource {
	it := newIterator(labels)
	return func(result []uint64) {
		it.Next(result)
	}
}

// OR computes logical OR of labels.
func OR(ls ...[]uint64) LabelSource {
	its := make([]*iterator, len(ls))
	for i, l := range ls {
		its[i] = newIterator(l)
	}
	it0 := its[0]
	its = its[1:]
	return func(result []uint64) {
		it0.Next(result)
		for _, it := range its {
			it.Or(result)
		}
	}
}

// AND computes logical AND of labels.
func AND(ss ...LabelSource) LabelSource {
	result2 := make([]uint64, numOfBits)
	s0 := ss[0]
	ss = ss[1:]
	return func(result []uint64) {
		s0(result)
		for _, s := range ss {
			s(result2)
			for i, r := range result2 {
				result[i] &= r
			}
		}
	}
}
