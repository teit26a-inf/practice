package examples

import "fmt"

func ExampleSplitCents() {
	euros, rest := SplitCents(1234)
	fmt.Println(euros, rest)
	fmt.Println(SplitCents(105))
	fmt.Println(SplitCents(99))
	fmt.Println(SplitCents(500))

	// Output:
	// 12 34
	// 1 5
	// 0 99
	// 5 0
}

func ExampleFormatPrice() {
	fmt.Println(FormatPrice(1234))
	fmt.Println(FormatPrice(105))
	fmt.Println(FormatPrice(99))
	fmt.Println(FormatPrice(500))

	// Output:
	// 12.34 EUR
	// 1.05 EUR
	// 0.99 EUR
	// 5.00 EUR
}

func ExamplePrintReceiptLine() {
	PrintReceiptLine("coffee", 250)
	PrintReceiptLine("cake", 1205)

	// Output:
	// coffee: 2.50 EUR
	// cake: 12.05 EUR
}
