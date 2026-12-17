package exercises

import "fmt"

func ExampleIsVowel() {
	fmt.Println(IsVowel('a'))
	fmt.Println(IsVowel('U'))
	fmt.Println(IsVowel('b'))
	fmt.Println(IsVowel('?'))

	// Output:
	// true
	// true
	// false
	// false
}

func ExampleCountVowels() {
	fmt.Println(CountVowels("Hello World"))
	fmt.Println(CountVowels("AEIOU aeiou"))
	fmt.Println(CountVowels("rhythm"))
	fmt.Println(CountVowels(""))

	// Output:
	// 3
	// 10
	// 0
	// 0
}

func ExampleRemoveVowels() {
	fmt.Println(RemoveVowels("Hello World"))
	fmt.Println(RemoveVowels("Programming in Go"))
	fmt.Printf("%q\n", RemoveVowels("aeiou"))

	// Output:
	// Hll Wrld
	// Prgrmmng n G
	// ""
}

func ExampleIsLetter() {
	fmt.Println(IsLetter('a'))
	fmt.Println(IsLetter('Z'))
	fmt.Println(IsLetter('7'))
	fmt.Println(IsLetter(' '))
	fmt.Println(IsLetter('ä'))

	// Output:
	// true
	// true
	// false
	// false
	// false
}

func ExampleCountConsonants() {
	fmt.Println(CountConsonants("Hello World"))
	fmt.Println(CountConsonants("rhythm"))
	fmt.Println(CountConsonants("R2-D2, go!"))
	fmt.Println(CountConsonants("aeiou"))

	// Output:
	// 7
	// 6
	// 3
	// 0
}

func ExampleIsValidUsername() {
	fmt.Println(IsValidUsername("ada"))
	fmt.Println(IsValidUsername("gopher2024"))
	fmt.Println(IsValidUsername("go"))
	fmt.Println(IsValidUsername("averylongname"))
	fmt.Println(IsValidUsername("Ada"))
	fmt.Println(IsValidUsername("ada_l"))
	fmt.Println(IsValidUsername("jürgen"))

	// Output:
	// true
	// true
	// false
	// false
	// false
	// false
	// false
}
