package optional

type T[V any] struct {
	ptr *V
}

func Of[V any](v V) T[V] { return T[V]{ptr: &v} }

func (o T[V]) Get() (V, bool) {
	// BUG: no nil check
	return *o.ptr, true
}
