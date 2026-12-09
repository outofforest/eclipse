package eclipse

// ValueBoolFunc returns bool value from object.
type ValueBoolFunc[T any] func(o T) bool

var _ Filter[struct{}] = &BoolFilter[struct{}]{}

// BoolFilter matches items having boolean value set.
type BoolFilter[T any] struct {
	boolFunc ValueBoolFunc[T]
	encoder  *encoder
	index    uint64
}

// NewBoolFilter creates new boolean filter.
func NewBoolFilter[T any](boolFunc ValueBoolFunc[T]) *BoolFilter[T] {
	return &BoolFilter[T]{
		boolFunc: boolFunc,
		encoder:  newEncoder(),
	}
}

// Add adds object to filter.
func (b *BoolFilter[T]) Add(o T) {
	if b.boolFunc(o) {
		b.encoder.Set(b.index)
	}
	b.index++
}

// Match returns factory producing object matcher.
func (b *BoolFilter[T]) Match(o T, iv IntegrationVariant) LabelSourceFactory {
	if b.boolFunc(o) {
		return Direct(iv, b.encoder.Labels())
	}
	return nil
}
