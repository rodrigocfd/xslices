package xslices

import (
	"fmt"
)

func ExampleAllTrueFunc() {
	nums := []int{51, 52, 53}

	allGreaterThan50 := AllTrueFunc(nums, func(n int) bool {
		return n > 50
	})

	fmt.Printf("All numbers greater than 50: %t", allGreaterThan50)
	// Output: All numbers greater than 50: true
}

func ExampleCountFunc() {
	nums := []int{33, 12, 40, 21}

	nGreaterThan20 := CountFunc(nums, func(n int) bool {
		return n > 20
	})

	fmt.Printf("Numbers greater than 20: %d\n", nGreaterThan20)
	// Output: Numbers greater than 20: 3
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

func ExampleShallowCopy() {
	nums := []int{30, 40, 50}

	cloned := ShallowCopy(nums)

	fmt.Println(cloned)
	// Output: [30 40 50]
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
