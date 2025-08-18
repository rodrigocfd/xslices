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
