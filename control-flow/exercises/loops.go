package exercises

// Diese Aufgaben üben Schleifen, die mit Zahlen rechnen, Zahlen ausgeben
// oder so lange laufen, bis eine Bedingung nicht mehr zutrifft.

// Factorial erwartet eine Zahl `n >= 0` und liefert ihre Fakultät, also
// das Produkt aller Zahlen von `1` bis `n`: Für `4` ist das
// `1 * 2 * 3 * 4 = 24`. Die Fakultät von `0` ist `1`.
//
// TODO
func Factorial(n int) int {
	return 0
}

// SumMultiples erwartet zwei Zahlen `n >= 0` und `k > 0` und liefert die
// Summe aller Zahlen von `1` bis `n`, die durch `k` teilbar sind.
// Für `n = 10` und `k = 3` ist das `3 + 6 + 9 = 18`.
//
// TODO
func SumMultiples(n int, k int) int {
	return 0
}

// FizzBuzz erwartet eine Zahl `n` und gibt die Zahlen von `1` bis `n`
// aus, jede in einer eigenen Zeile. Dabei gibt es drei Ausnahmen:
// Statt einer Zahl, die durch `3` und durch `5` teilbar ist, steht dort
// "FizzBuzz". Statt einer anderen Zahl, die durch `3` teilbar ist, steht
// dort "Fizz", und statt einer anderen Zahl, die durch `5` teilbar ist, "Buzz".
//
// TODO
func FizzBuzz(n int) {
}

// DigitSum erwartet eine Zahl `n >= 0` und liefert ihre Quersumme, also
// die Summe ihrer Ziffern: Für `472` ist das `4 + 7 + 2 = 13`.
//
// TODO
func DigitSum(n int) int {
	return 0
}

// CollatzSteps erwartet eine Zahl `n >= 1` und verändert sie Schritt für
// Schritt nach dieser Regel: Ist `n` gerade, wird es halbiert, sonst wird
// es durch `3*n + 1` ersetzt. Sie liefert die Anzahl der Schritte, bis
// `n` gleich `1` ist. Für `6` sind das `8` Schritte:
// `6, 3, 10, 5, 16, 8, 4, 2, 1`.
//
// Ob diese Folge für jede Zahl irgendwann bei `1` ankommt, ist eine offene
// Frage der Mathematik (die Collatz-Vermutung). Für alle bisher
// ausprobierten Zahlen ist das so.
//
// TODO
func CollatzSteps(n int) int {
	return 0
}
