package examples

import "fmt"

func ExampleTotal() {
	fmt.Println(Total([]int{250, 1299, 99}))
	fmt.Println(Total([]int{}))

	// Output:
	// 1648
	// 0
}

func ExampleCountAbove() {
	prices := []int{250, 1299, 99, 1000, 4999}
	fmt.Println(CountAbove(prices, 1000))
	fmt.Println(CountAbove(prices, 100))
	fmt.Println(CountAbove([]int{}, 100))

	// Output:
	// 2
	// 4
	// 0
}

func ExampleHasFreeItem() {
	fmt.Println(HasFreeItem([]int{250, 0, 99}))
	fmt.Println(HasFreeItem([]int{250, 1299, 99}))
	fmt.Println(HasFreeItem([]int{}))

	// Output:
	// true
	// false
	// false
}

func ExampleMostExpensive() {
	fmt.Println(MostExpensive([]int{250, 1299, 99}))
	fmt.Println(MostExpensive([]int{99}))
	fmt.Println(MostExpensive([]int{}))

	// Output:
	// 1299
	// 99
	// 0
}

func ExampleDiscounted() {
	prices := []int{1000, 999, 250}
	fmt.Println(Discounted(prices, 20))
	fmt.Println(prices)
	fmt.Println(Discounted([]int{}, 20))

	// Output:
	// [800 799 200]
	// [1000 999 250]
	// []
}

func ExampleCheapItems() {
	prices := []int{250, 1299, 99, 1000, 4999}
	fmt.Println(CheapItems(prices, 1000))
	fmt.Println(CheapItems(prices, 50))

	// Output:
	// [250 99 1000]
	// []
}
