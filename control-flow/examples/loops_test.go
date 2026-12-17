package examples

import "fmt"

func ExamplePower() {
	fmt.Println(Power(2, 3))
	fmt.Println(Power(10, 4))
	fmt.Println(Power(-3, 3))
	fmt.Println(Power(7, 0))

	// Output:
	// 8
	// 10000
	// -27
	// 1
}

func ExampleCountMultiples() {
	fmt.Println(CountMultiples(10, 3))
	fmt.Println(CountMultiples(10, 5))
	fmt.Println(CountMultiples(10, 11))
	fmt.Println(CountMultiples(0, 3))

	// Output:
	// 3
	// 2
	// 0
	// 0
}

func ExamplePrintTimesRow() {
	PrintTimesRow(7)

	// Output:
	// 1 x 7 = 7
	// 2 x 7 = 14
	// 3 x 7 = 21
	// 4 x 7 = 28
	// 5 x 7 = 35
	// 6 x 7 = 42
	// 7 x 7 = 49
	// 8 x 7 = 56
	// 9 x 7 = 63
	// 10 x 7 = 70
}

func ExampleCountDigits() {
	fmt.Println(CountDigits(472))
	fmt.Println(CountDigits(10))
	fmt.Println(CountDigits(9))
	fmt.Println(CountDigits(0))

	// Output:
	// 3
	// 2
	// 1
	// 1
}

func ExampleHalvings() {
	fmt.Println(Halvings(9))
	fmt.Println(Halvings(8))
	fmt.Println(Halvings(2))
	fmt.Println(Halvings(1))

	// Output:
	// 3
	// 3
	// 1
	// 0
}
