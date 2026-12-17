package examples

import "fmt"

func ExampleIsDigit() {
	fmt.Println(IsDigit('0'))
	fmt.Println(IsDigit('7'))
	fmt.Println(IsDigit('a'))
	fmt.Println(IsDigit(' '))

	// Output:
	// true
	// true
	// false
	// false
}

func ExampleCountDigitChars() {
	fmt.Println(CountDigitChars("R2-D2"))
	fmt.Println(CountDigitChars("0621 / 123-45"))
	fmt.Println(CountDigitChars("no digits"))
	fmt.Println(CountDigitChars(""))

	// Output:
	// 2
	// 9
	// 0
	// 0
}

func ExampleOnlyDigits() {
	fmt.Println(OnlyDigits("0621 / 123-45"))
	fmt.Println(OnlyDigits("R2-D2"))
	fmt.Printf("%q\n", OnlyDigits("no digits"))

	// Output:
	// 062112345
	// 22
	// ""
}

func ExampleIsNumber() {
	fmt.Println(IsNumber("2024"))
	fmt.Println(IsNumber("0"))
	fmt.Println(IsNumber("20 24"))
	fmt.Println(IsNumber("-5"))
	fmt.Println(IsNumber(""))

	// Output:
	// true
	// true
	// false
	// false
	// false
}
