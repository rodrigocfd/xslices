package xslices

import (
	"iter"
	"slices"
)

// AllTrueFunc returns true if the predicate returns true for all elements.
func AllTrueFunc[S ~[]T, T any](src S, pred func(elem T) bool) bool {
	for _, elem := range src {
		if !pred(elem) {
			return false
		}
	}
	return true
}

// CollectFirst is similar to [slices.Collect], but it collects only the first
// value of each [iter.Seq2] into a new slice. The second value is discarded.
func CollectFirst[T, U any](seq iter.Seq2[T, U]) []T {
	res := make([]T, 0)
	for v := range seq {
		res = append(res, v)
	}
	return res
}

// CollectSecond is similar to [slices.Collect], but it collects only the second
// value of each [iter.Seq2] into a new slice. The first value is discarded.
func CollectSecond[T, U any](seq iter.Seq2[T, U]) []U {
	res := make([]U, 0)
	for _, v := range seq {
		res = append(res, v)
	}
	return res
}

// CountFunc counts how many times the predicate returns true.
func CountFunc[T any](src []T, pred func(elem T) bool) int {
	count := 0
	for _, elem := range src {
		if pred(elem) {
			count++
		}
	}
	return count
}

// Filter iterates over the indexes and values of a slice, to which the
// predicate returns true.
func Filter[S ~[]T, T any](src S, pred func(index int, elem T) bool) iter.Seq2[int, T] {
	return func(yield func(int, T) bool) {
		for i, v := range src {
			if pred(i, v) {
				if !yield(i, v) {
					break
				}
			}
		}
	}
}

// LastIndex returns the index of the last occurrence of elem in src, or -1 if
// not present.
func LastIndex[S ~[]T, T comparable](src S, elem T) int {
	for i := len(src) - 1; i >= 0; i-- {
		if elem == src[i] {
			return i
		}
	}
	return -1
}

// LastIndexFunc returns the index of the last element to which the predicate
// returns true.
func LastIndexFunc[S ~[]T, T any](src S, pred func(elem T) bool) int {
	for i := len(src) - 1; i >= 0; i-- {
		if pred(src[i]) {
			return i
		}
	}
	return -1
}

// Map returns a new slice with each element mapped into a new one, according to
// the given callback.
func Map[T, U any](src []T, fun func(index int, elem T) U) []U {
	mapped := make([]U, 0, len(src))
	for i := range len(src) {
		mapped = append(mapped, fun(i, src[i]))
	}
	return mapped
}

// ShallowClone returns a newly allocated slice with each element copied.
func ShallowClone[T any](src []T) []T {
	cloned := make([]T, len(src))
	copy(cloned, src)
	return cloned
}

// Split iterates over slices over the original slice, separated by the given
// separator.
func Split[S ~[]T, T comparable](src S, separator T) iter.Seq[[]T] {
	return func(yield func([]T) bool) {
		for {
			sepIdx := slices.Index(src, separator)
			if sepIdx == -1 { // separator not found
				yield(src) // last part with all remaining elements
				break
			}
			if !yield(src[:sepIdx]) {
				break
			}
			src = src[sepIdx+1:]
		}
	}
}

// Trim returns a subslice without the first and last elements which
// contiguously match the given element.
func Trim[T comparable](src []T, elem T) []T {
	return TrimRight(TrimLeft(src, elem), elem)
}

// TrimLeft returns a subslice without the first elements which contiguously
// match the given element.
func TrimLeft[T comparable](src []T, elem T) []T {
	for i := range len(src) {
		if src[i] != elem {
			return src[i:]
		}
	}
	return []T{}
}

// TrimRight returns a subslice without the last elements which contiguously
// match the given element.
func TrimRight[T comparable](src []T, elem T) []T {
	for i := len(src) - 1; i >= 0; i-- {
		if src[i] != elem {
			return src[:i+1]
		}
	}
	return []T{}
}
