package xslices

// Returns a new slice with each element mapped into a new one, according to the
// given callback.
func Map[T, U any](src []T, fun func(index int, elem T) U) []U {
	mapped := make([]U, 0, len(src))
	for i := range len(src) {
		mapped = append(mapped, fun(i, src[i]))
	}
	return mapped
}
