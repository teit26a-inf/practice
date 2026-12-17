package examples

// Diese Datei enthält Beispiele für Schleifen, die mit Zahlen rechnen.
// Bei den ersten steht vorher fest, wie oft sie laufen. Bei den letzten
// hängt das von einer Bedingung ab, die sich in der Schleife ändert.

import "fmt"

// Power erwartet eine Basis und einen Exponenten `exponent >= 0` und
// liefert die Potenz, also das Produkt aus `exponent` Faktoren, die alle
// gleich der Basis sind: Für `2` und `3` ist das `2 * 2 * 2 = 8`.
// Für den Exponenten `0` ist das Ergebnis `1`.
func Power(base int, exponent int) int {
	result := 1
	for i := 0; i < exponent; i += 1 {
		result *= base
	}
	return result
	// Produkt in einer Schleife:
	// - Wie bei einer Summe gibt es eine Hilfsvariable für das Ergebnis,
	//   die in jedem Durchlauf verändert wird.
	// - Für ein Produkt startet sie mit `1` statt mit `0`,
	//   sonst wäre das Ergebnis immer `0`.
	// - `result *= base` ist die Kurzform von `result = result * base`.
	// - Die Zählvariable `i` zählt hier nur die Durchläufe.
	// - Für den Exponenten `0` läuft die Schleife nicht, das Ergebnis bleibt `1`.
}

// CountMultiples erwartet zwei Zahlen `n >= 0` und `k > 0` und liefert,
// wie viele der Zahlen von `1` bis `n` durch `k` teilbar sind.
// Für `n = 10` und `k = 3` sind das `3`, nämlich `3`, `6` und `9`.
func CountMultiples(n int, k int) int {
	count := 0
	for i := 1; i <= n; i += 1 {
		if i%k == 0 {
			count += 1
		}
	}
	return count
	// Zählen mit Bedingung:
	// - Die Schleife läuft über alle Zahlen von `1` bis einschließlich `n`,
	//   deshalb `i := 1` und `i <= n`.
	// - `i%k == 0` prüft, ob `i` ohne Rest durch `k` teilbar ist.
	// - Die Zählvariable `count` wird nur erhöht, wenn die Bedingung zutrifft.
}

// PrintTimesRow erwartet eine Zahl `n` und gibt ihre Einmaleins-Reihe aus,
// also die Rechnungen `1 x n` bis `10 x n` mit Ergebnis, jede in einer Zeile.
func PrintTimesRow(n int) {
	for i := 1; i <= 10; i += 1 {
		fmt.Printf("%d x %d = %d\n", i, n, i*n)
	}
	// Ausgabe in einer Schleife:
	// - Jeder Durchlauf gibt eine Zeile aus.
	// - `fmt.Printf` setzt die Werte der Reihe nach für die Platzhalter
	//   `%d` ein. `\n` beendet die Zeile.
	// - Die Funktion liefert nichts zurück, ihr Ergebnis ist die Ausgabe.
}

// CountDigits erwartet eine Zahl `n >= 0` und liefert die Anzahl ihrer
// Stellen: Für `472` ist das `3`, für `0` ist es `1`.
func CountDigits(n int) int {
	count := 1
	for n >= 10 {
		n = n / 10
		count += 1
	}
	return count
	// Schleife mit Bedingung:
	// - `for n >= 10 { ... }` läuft, solange die Bedingung zutrifft.
	//   Wie oft das ist, steht vorher nicht fest.
	// - `n / 10` streicht die letzte Stelle: Aus `472` wird `47`.
	//   Umgekehrt liefert `n % 10` die letzte Stelle selbst, hier `2`.
	// - Jeder Durchlauf streicht eine Stelle, bis nur noch eine übrig ist.
	// - Der Parameter `n` wird dabei verändert. Das betrifft nur die
	//   Funktion selbst, nicht die Variable des Aufrufers.
}

// Halvings erwartet eine Zahl `n >= 1` und liefert, wie oft sie
// halbiert werden muss, bis `1` übrig bleibt. Dabei wird abgerundet:
// Aus `9` wird `4`, dann `2`, dann `1`, das Ergebnis ist also `3`.
func Halvings(n int) int {
	steps := 0
	for n > 1 {
		n = n / 2
		steps += 1
	}
	return steps
	// Schritte zählen, bis ein Ziel erreicht ist:
	// - Die Schleife verändert `n` in jedem Durchlauf und zählt die Schritte.
	// - Sie endet, sobald die Bedingung `n > 1` nicht mehr zutrifft.
	// - Für `n = 1` läuft sie gar nicht, das Ergebnis ist `0`.
	// - `n` muss sich in der Schleife so ändern, dass die Bedingung
	//   irgendwann nicht mehr zutrifft. Sonst endet die Schleife nie.
}
