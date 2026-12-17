package examples

func ExamplePrintDicePairs() {
	PrintDicePairs(4)

	// Output:
	// 1 + 3
	// 2 + 2
	// 3 + 1
}

func ExamplePrintDicePairs_impossible() {
	PrintDicePairs(13)

	// Output:
}
