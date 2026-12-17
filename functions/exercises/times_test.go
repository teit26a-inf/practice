package exercises

import "fmt"

func ExampleSplitMinutes() {
	hour, minute := SplitMinutes(125)
	fmt.Println(hour, minute)
	fmt.Println(SplitMinutes(90))
	fmt.Println(SplitMinutes(59))
	fmt.Println(SplitMinutes(1439))

	// Output:
	// 2 5
	// 1 30
	// 0 59
	// 23 59
}

func ExampleFormatTime() {
	fmt.Println(FormatTime(125))
	fmt.Println(FormatTime(0))
	fmt.Println(FormatTime(600))
	fmt.Println(FormatTime(1439))

	// Output:
	// 02:05
	// 00:00
	// 10:00
	// 23:59
}

func ExampleArrival() {
	fmt.Println(Arrival(425, 255))
	fmt.Println(Arrival(1410, 45))
	fmt.Println(Arrival(1380, 60))
	fmt.Println(Arrival(0, 0))

	// Output:
	// 11:20
	// 00:15
	// 00:00
	// 00:00
}

func ExamplePrintConnection() {
	PrintConnection("Berlin", 425, 255)
	PrintConnection("Paris", 1350, 600)

	// Output:
	// Berlin: 07:05 - 11:20
	// Paris: 22:30 - 08:30
}
