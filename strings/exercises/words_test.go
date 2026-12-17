package exercises

import "fmt"

func ExampleCountLongWords() {
	text := "Go is a programming language"
	fmt.Println(CountLongWords(text, 3))
	fmt.Println(CountLongWords(text, 2))
	fmt.Println(CountLongWords(text, 20))
	fmt.Println(CountLongWords("", 1))

	// Output:
	// 2
	// 4
	// 0
	// 0
}

func ExampleShortestWord() {
	fmt.Println(ShortestWord("Go is a programming language"))
	fmt.Println(ShortestWord("three two one"))
	fmt.Println(ShortestWord("hello"))
	fmt.Printf("%q\n", ShortestWord(""))

	// Output:
	// a
	// two
	// hello
	// ""
}

func ExampleHashtag() {
	fmt.Println(Hashtag("go is fun"))
	fmt.Println(Hashtag("  hello   World "))
	fmt.Println(Hashtag("iPhone release"))
	fmt.Println(Hashtag(""))

	// Output:
	// #GoIsFun
	// #HelloWorld
	// #IPhoneRelease
	// #
}

func ExampleMask() {
	fmt.Println(Mask("1234567890"))
	fmt.Println(Mask("12345"))
	fmt.Println(Mask("1234"))
	fmt.Printf("%q\n", Mask(""))

	// Output:
	// ******7890
	// *2345
	// 1234
	// ""
}

func ExampleJoinWithAnd() {
	fmt.Println(JoinWithAnd([]string{"Anna", "Ben", "Clara", "David"}))
	fmt.Println(JoinWithAnd([]string{"Anna", "Ben", "Clara"}))
	fmt.Println(JoinWithAnd([]string{"Anna", "Ben"}))
	fmt.Println(JoinWithAnd([]string{"Anna"}))
	fmt.Printf("%q\n", JoinWithAnd([]string{}))

	// Output:
	// Anna, Ben, Clara and David
	// Anna, Ben and Clara
	// Anna and Ben
	// Anna
	// ""
}
