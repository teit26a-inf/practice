package examples

// Diese Datei enthält Beispiele, in denen es auf die Position (den Index)
// der Elemente ankommt: Ein Element wird mit seinem Vorgänger oder mit dem
// Element an derselben Stelle einer zweiten Liste verglichen, die Liste
// wird rückwärts durchlaufen oder an einzelnen Stellen verändert.

// IndexOf erwartet eine Liste von Zahlen und eine gesuchte Zahl und liefert
// die Position, an der die Zahl zum ersten Mal vorkommt. Kommt sie nicht
// vor, liefert sie `-1`.
func IndexOf(numbers []int, wanted int) int {
	for i, number := range numbers {
		if number == wanted {
			return i
		}
	}
	return -1
	// Muster "Position suchen":
	// - Wie bei "Gibt es ein Element, das ...?" endet die Suche beim ersten Treffer.
	// - Diesmal wird der Index gebraucht, deshalb steht `i` statt `_` vor `range`.
	// - `-1` ist keine gültige Position und zeigt deshalb an,
	//   dass die Zahl nicht vorkommt.
}

// Differences erwartet eine Liste von Zahlen und liefert eine neue Liste mit
// den Unterschieden zwischen benachbarten Zahlen: Für `[3, 5, 4]` ist das
// `[2, -1]`, also `5 - 3` und `4 - 5`. Die neue Liste ist ein Element kürzer
// als die ursprüngliche. Für weniger als zwei Zahlen ist sie leer.
func Differences(numbers []int) []int {
	result := []int{}
	for i := 1; i < len(numbers); i += 1 {
		result = append(result, numbers[i]-numbers[i-1])
	}
	return result
	// Muster "Mit dem Vorgänger vergleichen":
	// - `numbers[i-1]` ist das Element vor `numbers[i]`.
	// - Das erste Element hat keinen Vorgänger, deshalb startet `i` bei `1`.
	// - Hier passt die Zähler-Schleife besser als `range`,
	//   weil in jedem Durchlauf zwei Elemente gebraucht werden.
}

// CountSame erwartet zwei gleich lange Listen von Zahlen und liefert, an wie
// vielen Positionen beide Listen dieselbe Zahl enthalten.
func CountSame(a []int, b []int) int {
	count := 0
	for i := range a {
		if a[i] == b[i] {
			count += 1
		}
	}
	return count
	// Muster "Zwei Listen gleichzeitig durchlaufen":
	// - Die Schleife läuft über die Indizes der ersten Liste.
	// - Mit demselben Index wird auf beide Listen zugegriffen.
	// - Wäre `b` kürzer als `a`, bräche das Programm mit dem Fehler
	//   `index out of range` ab.
}

// Reversed erwartet eine Liste von Zahlen und liefert eine neue Liste mit
// denselben Zahlen in umgekehrter Reihenfolge.
func Reversed(numbers []int) []int {
	result := []int{}
	for i := len(numbers) - 1; i >= 0; i -= 1 {
		result = append(result, numbers[i])
	}
	return result
	// Rückwärts durch eine Liste:
	// - Der letzte Index ist `len(numbers) - 1`, weil die Zählung bei `0` beginnt.
	// - Die Schleife zählt mit `i -= 1` rückwärts, solange `i >= 0` ist.
	// - Für eine leere Liste startet `i` bei `-1`, und die Schleife läuft nicht.
}

// ReplaceNegatives erwartet eine Liste von Zahlen und ersetzt darin jede
// negative Zahl durch `0`. Sie liefert keine neue Liste, sondern verändert
// die übergebene Liste.
func ReplaceNegatives(numbers []int) {
	for i := range numbers {
		if numbers[i] < 0 {
			numbers[i] = 0
		}
	}
	// Eine Liste verändern:
	// - `numbers[i] = 0` überschreibt das Element an der Stelle `i`.
	// - Die Funktion arbeitet mit denselben Elementen wie der Aufrufer.
	//   Die Änderung ist nach dem Aufruf deshalb auch dort zu sehen.
	// - Mit `for _, number := range numbers` und `number = 0` ginge das nicht:
	//   `number` ist nur eine Kopie des Elements.
}
