package eclipse

// ValueDictionaryFunc returns dictionary from object.
type ValueDictionaryFunc[T, U any] func(o T) []U

var _ Filter[struct{}] = &dictionaryFilter[struct{}, int]{}

type dictionaryFilter[T any, U comparable] struct {
	dictFunc  ValueDictionaryFunc[T, U]
	logicFunc func(startIndex uint64, iv IntegrationVariant, ls ...[]uint64) LabelSource
	encoders  map[U]*encoder
	index     uint64
}

// NewDictionaryFilter returns filter creating map for each item in dictionary.
func NewDictionaryFilter[T any, U comparable](
	dictFunc ValueDictionaryFunc[T, U],
	logicFunc func(startIndex uint64, iv IntegrationVariant, ls ...[]uint64) LabelSource,
) Filter[T] {
	return &dictionaryFilter[T, U]{
		dictFunc:  dictFunc,
		logicFunc: logicFunc,
		encoders:  map[U]*encoder{},
	}
}

func (d *dictionaryFilter[T, U]) Add(o T) {
	values := d.dictFunc(o)
	for _, v := range values {
		e, exists := d.encoders[v]
		if !exists {
			e = newEncoder()
			d.encoders[v] = e
		}
		e.Set(d.index)
	}
	d.index++
}

func (d *dictionaryFilter[T, U]) Match(o T, iv IntegrationVariant, startChunkIndex uint64) LabelSource {
	values := d.dictFunc(o)
	if len(values) == 0 {
		if values == nil {
			return nil
		}
		return Direct(startChunkIndex, iv, []uint64{})
	}
	labels := make([][]uint64, 0, len(values))
	for _, v := range values {
		e := d.encoders[v]
		if e == nil {
			continue
		}
		labels = append(labels, e.Labels())
	}

	switch len(labels) {
	case 0:
		return nil
	case 1:
		return Direct(startChunkIndex, iv, labels[0])
	default:
		return d.logicFunc(startChunkIndex, iv, labels...)
	}
}
