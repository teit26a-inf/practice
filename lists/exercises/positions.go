package exercises

// Diese Aufgaben arbeiten mit den Positionen (Indizes) der Elemente:
// Sie suchen, vergleichen Nachbarn, durchlaufen zwei Listen gleichzeitig
// und verändern eine Liste an einzelnen Stellen.

// LastIndexOf erwartet eine Liste von Zahlen und eine gesuchte Zahl und
// liefert die Position, an der die Zahl zum letzten Mal vorkommt.
// Kommt sie nicht vor, liefert sie `-1`.
//
// TODO
func LastIndexOf(numbers []int, wanted int) int {
	return 0
}

// IsSorted erwartet eine Liste von Zahlen und liefert `true`, falls sie
// aufsteigend sortiert ist, also keine Zahl kleiner ist als die Zahl davor.
// Gleiche Zahlen hintereinander sind erlaubt. Listen mit weniger als zwei
// Zahlen sind immer sortiert.
//
// TODO
func IsSorted(numbers []int) bool {
	return false
}

// RunningTotals erwartet eine Liste von Punkten, die in den Runden eines
// Spiels erzielt wurden, und liefert eine neue Liste mit dem Punktestand
// nach jeder Runde: Für `[3, 5, 2]` ist das `[3, 8, 10]`.
//
// TODO
func RunningTotals(points []int) []int {
	return []int{}
}

// Score erwartet die Antworten auf die Fragen eines Quiz, z. B.
// `["a", "c", "b"]`, und eine gleich lange Liste mit den richtigen
// Antworten. Sie liefert die Anzahl der richtigen Antworten.
//
// TODO
func Score(answers []string, solution []string) int {
	return 0
}

// Swap erwartet eine Liste von Zahlen und zwei gültige Positionen `i` und `j`.
// Sie vertauscht die Elemente an diesen Positionen in der übergebenen Liste.
//
// TODO
func Swap(numbers []int, i int, j int) {
}

// ReverseInPlace erwartet eine Liste von Zahlen und kehrt die Reihenfolge
// ihrer Elemente um. Anders als `Reversed` aus den Beispielen erstellt sie
// dafür keine neue Liste, sondern verändert die übergebene Liste.
//
// TODO
func ReverseInPlace(numbers []int) {
}
