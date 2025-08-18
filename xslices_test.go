package xslices

import (
	"fmt"
)

func ExampleMap() {
	strs := []string{"abc", "xy", "1234"}

	lengths := Map(strs, func(index int, s string) int {
		return len(s)
	})

	fmt.Println(lengths)
	// Output: [3 2 4]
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
