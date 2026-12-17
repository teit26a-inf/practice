package exercises

import "fmt"

func ExampleFahrenheitToCelsius() {
	fmt.Printf("%.2f\n", FahrenheitToCelsius(32))
	fmt.Printf("%.2f\n", FahrenheitToCelsius(212))
	fmt.Printf("%.2f\n", FahrenheitToCelsius(98.6))
	fmt.Printf("%.2f\n", FahrenheitToCelsius(100))
	fmt.Printf("%.2f\n", FahrenheitToCelsius(-40))

	// Output:
	// 0.00
	// 100.00
	// 37.00
	// 37.78
	// -40.00
}

func ExampleCelsiusToKelvin() {
	fmt.Printf("%.2f\n", CelsiusToKelvin(0))
	fmt.Printf("%.2f\n", CelsiusToKelvin(100))
	fmt.Printf("%.2f\n", CelsiusToKelvin(-273.15))

	// Output:
	// 273.15
	// 373.15
	// 0.00
}

func ExampleFahrenheitToKelvin() {
	fmt.Printf("%.2f\n", FahrenheitToKelvin(32))
	fmt.Printf("%.2f\n", FahrenheitToKelvin(212))
	fmt.Printf("%.2f\n", FahrenheitToKelvin(-40))

	// Output:
	// 273.15
	// 373.15
	// 233.15
}

func ExampleIsFeverFahrenheit() {
	fmt.Println(IsFeverFahrenheit(98.6))
	fmt.Println(IsFeverFahrenheit(100))
	fmt.Println(IsFeverFahrenheit(101))
	fmt.Println(IsFeverFahrenheit(104))

	// Output:
	// false
	// false
	// true
	// true
}
