package examples

import "fmt"

func ExampleShippingCost() {
	fmt.Println(ShippingCost(800))
	fmt.Println(ShippingCost(1000))
	fmt.Println(ShippingCost(1001))
	fmt.Println(ShippingCost(5000))
	fmt.Println(ShippingCost(12000))

	// Output:
	// 499
	// 499
	// 699
	// 699
	// 999
}

func ExampleIsWeekend() {
	fmt.Println(IsWeekend("Saturday"))
	fmt.Println(IsWeekend("Sunday"))
	fmt.Println(IsWeekend("Monday"))

	// Output:
	// true
	// true
	// false
}

func ExampleIsOpen() {
	fmt.Println(IsOpen("Monday", 7))
	fmt.Println(IsOpen("Monday", 8))
	fmt.Println(IsOpen("Friday", 19))
	fmt.Println(IsOpen("Friday", 20))
	fmt.Println(IsOpen("Saturday", 10))

	// Output:
	// false
	// true
	// true
	// false
	// false
}

func ExampleSeason() {
	fmt.Println(Season(1))
	fmt.Println(Season(5))
	fmt.Println(Season(8))
	fmt.Println(Season(11))
	fmt.Println(Season(12))
	fmt.Println(Season(13))

	// Output:
	// winter
	// spring
	// summer
	// autumn
	// winter
	// unknown
}
