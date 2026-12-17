package exercises

import "fmt"

func ExampleClamp() {
	fmt.Println(Clamp(50, 0, 100))
	fmt.Println(Clamp(120, 0, 100))
	fmt.Println(Clamp(-5, 0, 100))
	fmt.Println(Clamp(0, 0, 100))
	fmt.Println(Clamp(7, 10, 20))

	// Output:
	// 50
	// 100
	// 0
	// 0
	// 10
}

func ExampleChangeVolume() {
	fmt.Println(ChangeVolume(50, 10))
	fmt.Println(ChangeVolume(50, -10))
	fmt.Println(ChangeVolume(95, 10))
	fmt.Println(ChangeVolume(5, -10))

	// Output:
	// 60
	// 40
	// 100
	// 0
}
