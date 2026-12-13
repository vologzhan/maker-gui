// Package optional переводит необязательные значения API (null) в нулевые значения и обратно.
package optional

// Value — значение по указателю; nil — нулевое.
func Value[T any](p *T) T {
	if p == nil {
		var zero T
		return zero
	}

	return *p
}

// Pointer — указатель на значение; нулевое — nil.
func Pointer[T comparable](v T) *T {
	var zero T
	if v == zero {
		return nil
	}

	return &v
}
