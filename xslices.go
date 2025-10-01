package xslices

import (
	"iter"
	"slices"
)

// AppendN appends n copies of elem to src, returning the new slice. If n is
// negative, AppendN panics.
func AppendN[S ~[]E, E any](src S, n int, elem E) S {
	res := slices.Grow(src, n)
	for range n {
		res = append(res, elem)
	}
	return res
}

// CollectFallible is similar to [slices.Collect], but it collects only the
// first value of each [iter.Seq2] into a new slice. The second returned value –
// the error – will be nil.
//
// However, if at any point of the iteration, the second value – the error – is
// not nil, the iteration stops and it returns nil and the error.
//
// In other words: CollectFallible returns a new slice with the first values of
// [iter.Seq2], but if there is an error, it stops the iteration and returns the
// error.
func CollectFallible[E any](seq iter.Seq2[E, error]) ([]E, error) {
	res := make([]E, 0)
	for v, err := range seq {
		if err != nil {
			return nil, err
		}
		res = append(res, v)
	}
	return res, nil
}

// CollectFirst is similar to [slices.Collect], but it collects only the first
// value of each [iter.Seq2] into a new slice. The second value is discarded.
func CollectFirst[A, B any](seq iter.Seq2[A, B]) []A {
	res := make([]A, 0)
	for v := range seq {
		res = append(res, v)
	}
	return res
}

// CollectSecond is similar to [slices.Collect], but it collects only the second
// value of each [iter.Seq2] into a new slice. The first value is discarded.
func CollectSecond[A, B any](seq iter.Seq2[A, B]) []B {
	res := make([]B, 0)
	for _, v := range seq {
		res = append(res, v)
	}
	return res
}

// CollectUnzip is similar to [slices.Collect], but it collects the first and
// second values of [iter.Seq2] into two new separated slices.
func CollectUnzip[A, B any](seq iter.Seq2[A, B]) ([]A, []B) {
	resA, resB := make([]A, 0), make([]B, 0)
	for a, b := range seq {
		resA = append(resA, a)
		resB = append(resB, b)
	}
	return resA, resB
}

// CountFunc calls pred for each element in src, and counts how many times pred
// returns true.
func CountFunc[E any](src []E, pred func(index int, elem E) bool) int {
	count := 0
	for i, v := range src {
		if pred(i, v) {
			count++
		}
	}
	return count
}

// Every returns true if all elements in src are equal to elem. The iteration
// stops at the first different element.
func Every[E comparable](src []E, elem E) bool {
	for _, v := range src {
		if v != elem {
			return false
		}
	}
	return true
}

// EveryFunc returns true if pred returns true for all elements in src. The
// iteration stops at the first return of false.
func EveryFunc[E any](src []E, pred func(index int, elem E) bool) bool {
	for i, v := range src {
		if !pred(i, v) {
			return false
		}
	}
	return true
}

// Filter calls pred for each element in src. If pred returns true, the index
// and value of this element will be returned in the [iter.Seq2].
func Filter[E any](src []E, pred func(index int, elem E) bool) iter.Seq2[int, E] {
	return func(yield func(int, E) bool) {
		for i, v := range src {
			if pred(i, v) {
				if !yield(i, v) {
					break
				}
			}
		}
	}
}

// Group runs fun for each element in src. The value returned by fun is used as
// the key for the resulting map, each key will contain a slice with the
// correspondent elements.
func Group[S ~[]E, E any, K comparable](src S, fun func(index int, elem E) K) map[K]S {
	finalMap := make(map[K]S, len(src))
	for i, v := range src {
		key := fun(i, v)
		if list, ok := finalMap[key]; ok {
			finalMap[key] = append(list, v)
		} else {
			finalMap[key] = []E{v}
		}
	}
	return finalMap
}

// IndexFunc is similar to [slices.Index], but pred also includes the element
// index.
//
// IndexFunc returns the index of the first element to which pred returns true,
// or -1 if none.
func IndexFunc[E any](src []E, pred func(index int, elem E) bool) int {
	for i, v := range src {
		if pred(i, v) {
			return i
		}
	}
	return -1
}

// LastIndex returns the index of the last occurrence of elem in src, or -1 if
// not present.
func LastIndex[E comparable](src []E, elem E) int {
	for i := len(src) - 1; i >= 0; i-- {
		if elem == src[i] {
			return i
		}
	}
	return -1
}

// LastIndexFunc returns the index of the last element to which pred returns
// true.
func LastIndexFunc[E any](src []E, pred func(index int, elem E) bool) int {
	for i := len(src) - 1; i >= 0; i-- {
		if pred(i, src[i]) {
			return i
		}
	}
	return -1
}

// Map returns a new slice with each element E in src mapped into a new element
// R, according to fun.
func Map[E, R any](src []E, fun func(index int, elem E) R) []R {
	mapped := make([]R, 0, len(src))
	for i := range len(src) {
		mapped = append(mapped, fun(i, src[i]))
	}
	return mapped
}

// Reduce calls fun for the first element in src, passing initVal in the acc
// argument. Then it calls fun for each subsequent element in src, passing the
// previously returned value in the acc argument.
//
// The final result of running fun across all elements in src is a single value.
func Reduce[E, R any](src []E, initVal R, fun func(acc R, index int, elem E) R) R {
	acc := initVal
	for i, v := range src {
		acc = fun(acc, i, v)
	}
	return acc
}

// RemoveDuplicates removes all the duplicated elements in src. In the case of
// duplicates, the first element is kept, the subsequent ones are removed.
//
// The returned slice points to the same memory of the original src, that is, no
// new allocation is made.
func RemoveDuplicates[S ~[]E, E comparable](src S) S {
	if len(src) < 2 {
		return src
	}

	curIdx := 1
NextElem:
	for curIdx < len(src) {
		for i := 0; i < curIdx; i++ {
			if src[curIdx] == src[i] {
				copy(src[i:len(src)-1], src[i+1:])
				clear(src[len(src)-1:])
				src = src[:len(src)-1]
				continue NextElem
			}
		}
		curIdx++
	}
	return src
}

// ShallowClone returns a newly allocated slice with each element copied.
func ShallowClone[S ~[]E, E any](src S) S {
	cloned := make([]E, len(src))
	copy(cloned, src)
	return cloned
}

// Split returns an [iter.Seq] with subslices over the original src, separated
// by sep.
func Split[S ~[]E, E comparable](src S, sep E) iter.Seq[S] {
	return func(yield func(S) bool) {
		for {
			sepIdx := slices.Index(src, sep)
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
// contiguously match elem.
func Trim[S ~[]E, E comparable](src S, elem E) S {
	return TrimRight(TrimLeft(src, elem), elem)
}

// TrimLeft returns a subslice without the first elements which contiguously
// match elem.
func TrimLeft[S ~[]E, E comparable](src S, elem E) S {
	for i := range len(src) {
		if src[i] != elem {
			return src[i:]
		}
	}
	return []E{}
}

// TrimRight returns a subslice without the last elements which contiguously
// match elem.
func TrimRight[S ~[]E, E comparable](src S, elem E) S {
	for i := len(src) - 1; i >= 0; i-- {
		if src[i] != elem {
			return src[:i+1]
		}
	}
	return []E{}
}
