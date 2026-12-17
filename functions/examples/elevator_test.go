package examples

import "fmt"

func ExampleAbs() {
	fmt.Println(Abs(-3))
	fmt.Println(Abs(3))
	fmt.Println(Abs(0))

	// Output:
	// 3
	// 3
	// 0
}

func ExampleFloors() {
	fmt.Println(Floors(2, 5))
	fmt.Println(Floors(5, 2))
	fmt.Println(Floors(-1, 3))
	fmt.Println(Floors(4, 4))

	// Output:
	// 3
	// 3
	// 4
	// 0
}

func ExampleRideSeconds() {
	fmt.Println(RideSeconds(2, 5))
	fmt.Println(RideSeconds(5, 0))
	fmt.Println(RideSeconds(0, -1))
	fmt.Println(RideSeconds(4, 4))

	// Output:
	// 19
	// 25
	// 13
	// 0
}
