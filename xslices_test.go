package xslices

import (
	"fmt"
	"slices"
)

func ExampleAllTrueFunc() {
	nums := []int{3, 4, 5}

	allPositive := AllTrueFunc(nums, func(n int) bool {
		return n > 0
	})

	fmt.Printf("All numbers are positive: %t", allPositive)
	// Output: All numbers are positive: true
}

func ExampleCollectFirst() {
	nums := []int{44, 45, 46}
	all := slices.All(nums)

	indexes := CollectFirst(all)

	fmt.Println(indexes)
	// Output: [0 1 2]
}

func ExampleCollectSecond() {
	nums := []int{44, 45, 46}
	all := slices.All(nums)

	indexes := CollectSecond(all)

	fmt.Println(indexes)
	// Output: [44 45 46]
}

func ExampleCountFunc() {
	nums := []int{33, -12, 40, 21}

	nPositive := CountFunc(nums, func(n int) bool {
		return n > 0
	})

	fmt.Printf("Positive numbers: %d\n", nPositive)
	// Output: Positive numbers: 3
}

func ExampleFilter() {
	strs := []string{"abc", "yyy", "axx"}

	seq := Filter(strs, func(i int, s string) bool {
		return s[0] == 'a'
	})

	for i, s := range seq {
		fmt.Printf("%d : %s starts with a\n", i, s)
	}
	// Output:
	// 0 : abc starts with a
	// 2 : axx starts with a
}

func ExampleLastIndex() {
	nums := []int{55, 10, 10, 9, 33}

	fmt.Println(LastIndex(nums, 10))
	fmt.Println(LastIndex(nums, 9))
	// Output:
	// 2
	// 3
}

func ExampleLastIndexFunc() {
	nums := []int{7, -1, 50, -4, 33}

	i := LastIndexFunc(nums, func(n int) bool {
		return n < 0
	})

	fmt.Println("Last negative at index", i)
	// Output: Last negative at index 3
}

func ExampleMap() {
	strs := []string{"abc", "xy", "1234"}

	lengths := Map(strs, func(index int, s string) int {
		return len(s)
	})

	fmt.Println(lengths)
	// Output: [3 2 4]
}

func ExampleShallowClone() {
	nums := []int{30, 40, 50}

	cloned := ShallowClone(nums)

	fmt.Println(cloned)
	// Output: [30 40 50]
}

func ExampleSplit() {
	nums := []int{11, 12, 333, 45, 333, 20, 21}

	for block := range Split(nums, 333) {
		fmt.Println(block)
	}
	// Output:
	// [11 12]
	// [45]
	// [20 21]
}

func ExampleTrim() {
	nums := []int{9, 9, 1, 2, 3, 9}

	noNine := Trim(nums, 9)

	fmt.Println(noNine)
	// Output: [1 2 3]
}

func ExampleTrimLeft() {
	nums := []int{4, 4, 4, 3, 2, 8}

	noFour := TrimLeft(nums, 4)

	fmt.Println(noFour)
	// Output: [3 2 8]
}

func ExampleTrimRight() {
	nums := []int{3, 5, 1, 7, 7}

	noSeven := TrimRight(nums, 7)

	fmt.Println(noSeven)
	// Output: [3 5 1]
}
