package exercises

import "fmt"

func ExampleLastIndexOf() {
	numbers := []int{4, 8, 15, 8}
	fmt.Println(LastIndexOf(numbers, 8))
	fmt.Println(LastIndexOf(numbers, 4))
	fmt.Println(LastIndexOf(numbers, 16))
	fmt.Println(LastIndexOf([]int{}, 4))

	// Output:
	// 3
	// 0
	// -1
	// -1
}

func ExampleIsSorted() {
	fmt.Println(IsSorted([]int{1, 3, 3, 7}))
	fmt.Println(IsSorted([]int{1, 3, 2, 7}))
	fmt.Println(IsSorted([]int{7, 3}))
	fmt.Println(IsSorted([]int{5}))
	fmt.Println(IsSorted([]int{}))

	// Output:
	// true
	// false
	// false
	// true
	// true
}

func ExampleRunningTotals() {
	points := []int{3, 5, 2}
	fmt.Println(RunningTotals(points))
	fmt.Println(points)
	fmt.Println(RunningTotals([]int{10, -4, 0, 6}))
	fmt.Println(RunningTotals([]int{}))

	// Output:
	// [3 8 10]
	// [3 5 2]
	// [10 6 6 12]
	// []
}

func ExampleScore() {
	solution := []string{"a", "c", "b", "d"}
	fmt.Println(Score([]string{"a", "c", "b", "d"}, solution))
	fmt.Println(Score([]string{"a", "b", "c", "d"}, solution))
	fmt.Println(Score([]string{"b", "a", "d", "c"}, solution))
	fmt.Println(Score([]string{}, []string{}))

	// Output:
	// 4
	// 2
	// 0
	// 0
}

func ExampleSwap() {
	numbers := []int{4, 8, 15, 16}
	Swap(numbers, 0, 2)
	fmt.Println(numbers)
	Swap(numbers, 3, 1)
	fmt.Println(numbers)
	Swap(numbers, 1, 1)
	fmt.Println(numbers)

	// Output:
	// [15 8 4 16]
	// [15 16 4 8]
	// [15 16 4 8]
}

func ExampleReverseInPlace() {
	even := []int{4, 8, 15, 16}
	ReverseInPlace(even)
	fmt.Println(even)

	odd := []int{1, 2, 3, 4, 5}
	ReverseInPlace(odd)
	fmt.Println(odd)

	empty := []int{}
	ReverseInPlace(empty)
	fmt.Println(empty)

	// Output:
	// [16 15 8 4]
	// [5 4 3 2 1]
	// []
}
