package eclipse

type (
	// Chunk is the chunk of 64 labels.
	Chunk [numOfBits]uint64

	// LabelSource is a source of labels.
	LabelSource func(result *Chunk) bool

	// LabelSourceFactory creates label sources matching items starting from provided index.
	LabelSourceFactory func(startChunkIndex uint64) LabelSource

	// IntegrationVariant instructs the logical operator on how to merge operation into result.
	IntegrationVariant uint8
)

const (
	// IntegrationVariantDirect means operation initializes and applies labels to the result.
	IntegrationVariantDirect IntegrationVariant = iota

	// IntegrationVariantOR means operation is ORed to the result without initialization.
	IntegrationVariantOR

	// IntegrationVariantAND means operation is ANDed to the result without initialization.
	IntegrationVariantAND
)

// Direct creates label source from label slice.
func Direct(iv IntegrationVariant, labels []uint64) LabelSourceFactory {
	return func(startChunkIndex uint64) LabelSource {
		it := newIterator(labels)
		it.Forward(startChunkIndex)

		switch iv {
		case IntegrationVariantDirect:
			return it.Load
		case IntegrationVariantOR:
			return it.Or
		case IntegrationVariantAND:
			return it.And
		default:
			panic("invalid integration variant")
		}
	}
}

// ORLabels computes logical OR of labels.
func ORLabels(iv IntegrationVariant, ls ...[]uint64) LabelSourceFactory {
	return func(startChunkIndex uint64) LabelSource {
		its := make([]*iterator, len(ls))
		for i, l := range ls {
			its[i] = newIterator(l)
			its[i].Forward(startChunkIndex)
		}

		switch iv {
		case IntegrationVariantDirect:
			it0 := its[0]
			its = its[1:]

			return func(result *Chunk) bool {
				res := it0.Load(result)

				for _, it := range its {
					res = it.Or(result) || res
				}
				return res
			}
		case IntegrationVariantOR:
			return func(result *Chunk) bool {
				var res bool
				for _, it := range its {
					res = it.Or(result) || res
				}
				return res
			}
		case IntegrationVariantAND:
			it0 := its[0]
			its = its[1:]

			var buf Chunk
			return func(result *Chunk) bool {
				res := it0.Load(&buf)
				for _, it := range its {
					res = it.Or(&buf) || res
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

// ANDLabels computes logical AND of labels.
func ANDLabels(iv IntegrationVariant, ls ...[]uint64) LabelSourceFactory {
	return func(startChunkIndex uint64) LabelSource {
		its := make([]*iterator, len(ls))
		for i, l := range ls {
			its[i] = newIterator(l)
			its[i].Forward(startChunkIndex)
		}

		switch iv {
		case IntegrationVariantDirect:
			it0 := its[0]
			its = its[1:]

			return func(result *Chunk) bool {
				res := it0.Load(result)
				for _, it := range its {
					res = it.And(result) || res
				}
				return res
			}
		case IntegrationVariantOR:
			it0 := its[0]
			its = its[1:]

			var buf Chunk
			return func(result *Chunk) bool {
				res := it0.Load(&buf)
				for _, it := range its {
					res = it.And(&buf) || res
				}

				for i, b := range buf {
					(*result)[i] |= b
				}

				return res
			}
		case IntegrationVariantAND:
			return func(result *Chunk) bool {
				var res bool
				for _, it := range its {
					res = it.And(result) || res
				}
				return res
			}
		default:
			panic("invalid integration variant")
		}
	}
}

// ANDNOTLabels computes logical AND with negation of labels.
func ANDNOTLabels(iv IntegrationVariant, ls ...[]uint64) LabelSourceFactory {
	return func(startChunkIndex uint64) LabelSource {
		its := make([]*iterator, len(ls))
		for i, l := range ls {
			its[i] = newIterator(l)
			its[i].Forward(startChunkIndex)
		}

		it0 := its[0]
		its = its[1:]

		switch iv {
		case IntegrationVariantDirect:
			return func(result *Chunk) bool {
				res := it0.Load(result)
				for _, it := range its {
					res = it.AndNot(result) || res
				}
				return res
			}
		case IntegrationVariantOR:
			var buf Chunk
			return func(result *Chunk) bool {
				res := it0.Load(&buf)
				for _, it := range its {
					res = it.AndNot(&buf) || res
				}

				for i, b := range buf {
					(*result)[i] |= b
				}

				return res
			}
		case IntegrationVariantAND:
			return func(result *Chunk) bool {
				res := it0.And(result)
				for _, it := range its {
					res = it.AndNot(result) || res
				}
				return res
			}
		default:
			panic("invalid integration variant")
		}
	}
}
