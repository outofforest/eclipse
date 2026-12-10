package eclipse

// ValueDictionaryFunc returns dictionary from object.
type ValueDictionaryFunc[T, U any] func(o T) []U

var _ Filter[struct{}] = &DictionaryFilter[struct{}, int]{}

// DictionaryFilter matches elements using dictionary of values.
type DictionaryFilter[T any, U comparable] struct {
	dictFunc  ValueDictionaryFunc[T, U]
	logicFunc func(iv IntegrationVariant, ls ...[]uint64) LabelSourceFactory
	encoders  map[U]*encoder
	index     uint64
}

// NewDictionaryFilter returns filter creating map for each item in dictionary.
func NewDictionaryFilter[T any, U comparable](
	dictFunc ValueDictionaryFunc[T, U],
	logicFunc func(iv IntegrationVariant, ls ...[]uint64) LabelSourceFactory,
) *DictionaryFilter[T, U] {
	return &DictionaryFilter[T, U]{
		dictFunc:  dictFunc,
		logicFunc: logicFunc,
		encoders:  map[U]*encoder{},
	}
}

// Add adds object to filter.
func (d *DictionaryFilter[T, U]) Add(o T) {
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

// Match returns factory producing object matcher.
func (d *DictionaryFilter[T, U]) Match(o T, iv IntegrationVariant) LabelSourceFactory {
	values := d.dictFunc(o)
	if len(values) == 0 {
		if values == nil {
			return nil
		}
		return Direct(iv, []uint64{})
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
		return Direct(iv, labels[0])
	default:
		return d.logicFunc(iv, labels...)
	}
}

// Keys returns keys with non-empty match with source.
func (d *DictionaryFilter[T, U]) Keys(source LabelSourceFactory) []U {
	items := make([]U, 0, len(d.encoders))

	var s LabelSource
	if source != nil {
		s = source(0)
	}
	if s == nil {
		for i := range d.encoders {
			items = append(items, i)
		}
		return items
	}

	its := make(map[U]*iterator, len(d.encoders))
	for i, e := range d.encoders {
		its[i] = newIterator(e.Labels())
	}

	var r Chunk
	for len(its) > 0 {
		if !s(&r) {
			break
		}
		for i, it := range its {
			if it.Any(&r) {
				items = append(items, i)
				delete(its, i)
			}
		}
	}
	return items
}
