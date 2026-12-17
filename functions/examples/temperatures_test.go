package examples

import "fmt"

func ExampleCelsiusToFahrenheit() {
	fmt.Printf("%.2f\n", CelsiusToFahrenheit(0))
	fmt.Printf("%.2f\n", CelsiusToFahrenheit(100))
	fmt.Printf("%.2f\n", CelsiusToFahrenheit(37))
	fmt.Printf("%.2f\n", CelsiusToFahrenheit(-40))

	// Output:
	// 32.00
	// 212.00
	// 98.60
	// -40.00
}

func ExampleKelvinToCelsius() {
	fmt.Printf("%.2f\n", KelvinToCelsius(0))
	fmt.Printf("%.2f\n", KelvinToCelsius(273.15))
	fmt.Printf("%.2f\n", KelvinToCelsius(300))

	// Output:
	// -273.15
	// 0.00
	// 26.85
}

func ExampleKelvinToFahrenheit() {
	fmt.Printf("%.2f\n", KelvinToFahrenheit(273.15))
	fmt.Printf("%.2f\n", KelvinToFahrenheit(373.15))
	fmt.Printf("%.2f\n", KelvinToFahrenheit(0))

	// Output:
	// 32.00
	// 212.00
	// -459.67
}

func ExampleIsFever() {
	fmt.Println(IsFever(36.8))
	fmt.Println(IsFever(38))
	fmt.Println(IsFever(39.5))

	// Output:
	// false
	// true
	// true
}
