package exercises

import "fmt"

func ExampleBatteryLevel() {
	fmt.Println(BatteryLevel(0))
	fmt.Println(BatteryLevel(9))
	fmt.Println(BatteryLevel(10))
	fmt.Println(BatteryLevel(29))
	fmt.Println(BatteryLevel(30))
	fmt.Println(BatteryLevel(79))
	fmt.Println(BatteryLevel(80))
	fmt.Println(BatteryLevel(100))

	// Output:
	// empty
	// empty
	// low
	// low
	// medium
	// medium
	// full
	// full
}

func ExampleIsValidTime() {
	fmt.Println(IsValidTime(0, 0))
	fmt.Println(IsValidTime(23, 59))
	fmt.Println(IsValidTime(24, 0))
	fmt.Println(IsValidTime(12, 60))
	fmt.Println(IsValidTime(-1, 30))
	fmt.Println(IsValidTime(8, -5))

	// Output:
	// true
	// true
	// false
	// false
	// false
	// false
}

func ExampleMayRide() {
	fmt.Println(MayRide(145, false))
	fmt.Println(MayRide(140, false))
	fmt.Println(MayRide(130, false))
	fmt.Println(MayRide(130, true))
	fmt.Println(MayRide(120, true))
	fmt.Println(MayRide(115, true))

	// Output:
	// true
	// true
	// false
	// true
	// true
	// false
}

func ExampleQuarter() {
	fmt.Println(Quarter(1))
	fmt.Println(Quarter(3))
	fmt.Println(Quarter(4))
	fmt.Println(Quarter(8))
	fmt.Println(Quarter(12))
	fmt.Println(Quarter(0))
	fmt.Println(Quarter(13))

	// Output:
	// 1
	// 1
	// 2
	// 3
	// 4
	// 0
	// 0
}

func ExampleNextTrafficLight() {
	fmt.Println(NextTrafficLight("red"))
	fmt.Println(NextTrafficLight("red-yellow"))
	fmt.Println(NextTrafficLight("green"))
	fmt.Println(NextTrafficLight("yellow"))
	fmt.Println(NextTrafficLight("blue"))

	// Output:
	// red-yellow
	// green
	// yellow
	// red
	// red
}
