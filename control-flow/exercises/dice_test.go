package exercises

import "fmt"

func ExampleCountDicePairs() {
	fmt.Println(CountDicePairs(2))
	fmt.Println(CountDicePairs(4))
	fmt.Println(CountDicePairs(7))
	fmt.Println(CountDicePairs(12))
	fmt.Println(CountDicePairs(13))

	// Output:
	// 1
	// 3
	// 6
	// 1
	// 0
}

func ExampleCountDicePairsAtLeast() {
	fmt.Println(CountDicePairsAtLeast(11))
	fmt.Println(CountDicePairsAtLeast(7))
	fmt.Println(CountDicePairsAtLeast(2))
	fmt.Println(CountDicePairsAtLeast(13))

	// Output:
	// 3
	// 21
	// 36
	// 0
}

func ExampleCountDiceTriples() {
	fmt.Println(CountDiceTriples(3))
	fmt.Println(CountDiceTriples(4))
	fmt.Println(CountDiceTriples(10))
	fmt.Println(CountDiceTriples(18))
	fmt.Println(CountDiceTriples(19))

	// Output:
	// 1
	// 3
	// 27
	// 1
	// 0
}
