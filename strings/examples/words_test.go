package examples

import "fmt"

func ExampleInitials() {
	fmt.Println(Initials("Ada Lovelace"))
	fmt.Println(Initials("grace  brewster murray hopper"))
	fmt.Println(Initials("Linus"))
	fmt.Printf("%q\n", Initials(""))

	// Output:
	// A.L.
	// G.B.M.H.
	// L.
	// ""
}

func ExampleLongestWord() {
	fmt.Println(LongestWord("Go is a programming language"))
	fmt.Println(LongestWord("one two six"))
	fmt.Printf("%q\n", LongestWord(""))

	// Output:
	// programming
	// one
	// ""
}

func ExampleAbbreviate() {
	fmt.Println(Abbreviate("Programming", 8))
	fmt.Println(Abbreviate("Programming", 11))
	fmt.Println(Abbreviate("Go", 8))
	fmt.Println(Abbreviate("Language", 3))

	// Output:
	// Progr...
	// Programming
	// Go
	// ...
}

func ExampleJoinWords() {
	fmt.Println(JoinWords([]string{"apples", "pears", "plums"}))
	fmt.Println(JoinWords([]string{"apples"}))
	fmt.Printf("%q\n", JoinWords([]string{}))

	// Output:
	// apples, pears, plums
	// apples
	// ""
}
