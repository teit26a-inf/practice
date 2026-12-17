package examples

import "fmt"

func ExampleIndexOf() {
	numbers := []int{4, 8, 15, 8}
	fmt.Println(IndexOf(numbers, 4))
	fmt.Println(IndexOf(numbers, 8))
	fmt.Println(IndexOf(numbers, 16))
	fmt.Println(IndexOf([]int{}, 4))

	// Output:
	// 0
	// 1
	// -1
	// -1
}

func ExampleDifferences() {
	fmt.Println(Differences([]int{3, 5, 4}))
	fmt.Println(Differences([]int{10, 10, 15, 5}))
	fmt.Println(Differences([]int{7}))
	fmt.Println(Differences([]int{}))

	// Output:
	// [2 -1]
	// [0 5 -10]
	// []
	// []
}

func ExampleCountSame() {
	fmt.Println(CountSame([]int{1, 2, 3, 4}, []int{1, 3, 2, 4}))
	fmt.Println(CountSame([]int{1, 2}, []int{2, 1}))
	fmt.Println(CountSame([]int{}, []int{}))

	// Output:
	// 2
	// 0
	// 0
}

func ExampleReversed() {
	numbers := []int{4, 8, 15}
	fmt.Println(Reversed(numbers))
	fmt.Println(numbers)
	fmt.Println(Reversed([]int{}))

	// Output:
	// [15 8 4]
	// [4 8 15]
	// []
}

func ExampleReplaceNegatives() {
	numbers := []int{3, -1, 0, -7, 5}
	ReplaceNegatives(numbers)
	fmt.Println(numbers)

	// Output:
	// [3 0 0 0 5]
}
