package exercises

import "fmt"

func ExampleFactorial() {
	fmt.Println(Factorial(4))
	fmt.Println(Factorial(5))
	fmt.Println(Factorial(1))
	fmt.Println(Factorial(0))

	// Output:
	// 24
	// 120
	// 1
	// 1
}

func ExampleSumMultiples() {
	fmt.Println(SumMultiples(10, 3))
	fmt.Println(SumMultiples(10, 5))
	fmt.Println(SumMultiples(100, 1))
	fmt.Println(SumMultiples(4, 5))

	// Output:
	// 18
	// 15
	// 5050
	// 0
}

func ExampleFizzBuzz() {
	FizzBuzz(15)

	// Output:
	// 1
	// 2
	// Fizz
	// 4
	// Buzz
	// Fizz
	// 7
	// 8
	// Fizz
	// Buzz
	// 11
	// Fizz
	// 13
	// 14
	// FizzBuzz
}

func ExampleDigitSum() {
	fmt.Println(DigitSum(472))
	fmt.Println(DigitSum(1000))
	fmt.Println(DigitSum(99999))
	fmt.Println(DigitSum(7))
	fmt.Println(DigitSum(0))

	// Output:
	// 13
	// 1
	// 45
	// 7
	// 0
}

func ExampleCollatzSteps() {
	fmt.Println(CollatzSteps(6))
	fmt.Println(CollatzSteps(8))
	fmt.Println(CollatzSteps(27))
	fmt.Println(CollatzSteps(1))

	// Output:
	// 8
	// 3
	// 111
	// 0
}
