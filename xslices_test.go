package xslices_test

import (
	"errors"
	"fmt"
	"iter"
	"slices"

	"github.com/rodrigocfd/xslices"
)

func ExampleAppendN() {
	nums := []int{4, 5, 6}
	nums = xslices.AppendN(nums, 3, 900)
	fmt.Println(nums)
	// Output: [4 5 6 900 900 900]
}

func ExampleCollectFallible() {
	generateNums := func() iter.Seq2[int, error] {
		return func(yield func(int, error) bool) {
			nums := []int{44, 45, 46}
			errs := []error{nil, errors.New("oops!"), nil}

			for i := range len(nums) {
				if !yield(nums[i], errs[i]) {
					return
				}
			}
		}
	}

	numsErrs := generateNums()
	nums, err := xslices.CollectFallible(numsErrs)
	fmt.Println(nums, err)
	// Output: [] oops!
}

func ExampleCollectFirst() {
	nums := []int{44, 45, 46}
	all := slices.All(nums)

	indexes := xslices.CollectFirst(all)

	fmt.Println(indexes)
	// Output: [0 1 2]
}

func ExampleCollectSecond() {
	nums := []int{44, 45, 46}
	all := slices.All(nums)

	vals := xslices.CollectSecond(all)

	fmt.Println(vals)
	// Output: [44 45 46]
}

func ExampleCollectUnzip() {
	nums := []int{44, 45, 46}
	all := slices.All(nums)

	indexes, vals := xslices.CollectUnzip(all)
	fmt.Println(indexes, vals)
	// Output: [0 1 2] [44 45 46]
}

func ExampleCountFunc() {
	strs := []string{"abc", "yyy", "axx"}

	nStartWithA := xslices.CountFunc(strs, func(i int, s string) bool {
		return s[0] == 'a'
	})

	fmt.Println("How many start with a:", nStartWithA)
	// Output: How many start with a: 2
}

func ExampleEvery() {
	nums := []int{3, 3, 3, 3}

	onlyThree := xslices.Every(nums, 3)

	fmt.Println("All elements are 3:", onlyThree)
	// Output: All elements are 3: true
}

func ExampleEveryFunc() {
	strs := []string{"abc", "ayy", "axx"}

	allStartWithA := xslices.EveryFunc(strs, func(i int, s string) bool {
		return s[0] == 'a'
	})

	fmt.Println("All strings start with a?", allStartWithA)
	// Output: All strings start with a? true
}

func ExampleFilter() {
	strs := []string{"abc", "yyy", "axx"}

	seq := xslices.Filter(strs, func(i int, s string) bool {
		return s[0] == 'a'
	})

	for i, s := range seq {
		fmt.Printf("%d : %s starts with a\n", i, s)
	}
	// Output:
	// 0 : abc starts with a
	// 2 : axx starts with a
}

func ExampleGroup() {
	nums := []int{-1, 8, 2, -9, 5}

	groups := xslices.Group(nums, func(i int, num int) string {
		if num < 0 {
			return "neg"
		}
		return "pos"
	})

	fmt.Println(groups)
	// Output: map[neg:[-1 -9] pos:[8 2 5]]
}

func ExampleIndexFunc() {
	strs := []string{"bbb", "axx", "app"}

	i := xslices.IndexFunc(strs, func(i int, s string) bool {
		return s[0] == 'a'
	})

	fmt.Println("Index of first string start with a:", i)
	// Output: Index of first string start with a: 1
}

func ExampleLastIndex() {
	nums := []int{55, 10, 10, 9, 33}

	fmt.Println(xslices.LastIndex(nums, 10))
	fmt.Println(xslices.LastIndex(nums, 9))
	// Output:
	// 2
	// 3
}

func ExampleLastIndexFunc() {
	strs := []string{"abc", "axx", "yyy"}

	i := xslices.LastIndexFunc(strs, func(i int, s string) bool {
		return s[0] == 'a'
	})

	fmt.Println("Index of last string start with a:", i)
	// Output: Index of last string start with a: 1
}

func ExampleMap() {
	strs := []string{"abc", "xy", "1234"}

	lengths := xslices.Map(strs, func(index int, s string) int {
		return len(s)
	})

	fmt.Println(lengths)
	// Output: [3 2 4]
}

func ExampleReduce() {
	runes := []rune{'x', 'y', 'z'}
	initStr := "aaa"

	finalStr := xslices.Reduce(runes, initStr, func(acc string, i int, r rune) string {
		return acc + string(r)
	})

	fmt.Println(finalStr)
	// Output: aaaxyz
}

func ExampleRemoveDuplicates() {
	nums := []int{1, 1, 2, 3, 3, 4}
	nums = xslices.RemoveDuplicates(nums)
	fmt.Println(nums)
	// Output: [1 2 3 4]
}

func ExampleShallowClone() {
	nums := []int{30, 40, 50}

	cloned := xslices.ShallowClone(nums)

	fmt.Println(cloned)
	// Output: [30 40 50]
}

func ExampleSplit() {
	nums := []int{11, 12, 333, 45, 333, 20, 21}

	for block := range xslices.Split(nums, 333) {
		fmt.Println(block)
	}
	// Output:
	// [11 12]
	// [45]
	// [20 21]
}

func ExampleTrim() {
	nums := []int{9, 9, 1, 2, 3, 9}

	noNine := xslices.Trim(nums, 9)

	fmt.Println(noNine)
	// Output: [1 2 3]
}

func ExampleTrimLeft() {
	nums := []int{4, 4, 4, 3, 2, 8}

	noFour := xslices.TrimLeft(nums, 4)

	fmt.Println(noFour)
	// Output: [3 2 8]
}

func ExampleTrimRight() {
	nums := []int{3, 5, 1, 7, 7}

	noSeven := xslices.TrimRight(nums, 7)

	fmt.Println(noSeven)
	// Output: [3 5 1]
}
