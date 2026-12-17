package examples

// Diese Datei zeigt verschachtelte Schleifen am Beispiel von zwei
// Würfeln mit den Augenzahlen `1` bis `6`.

import "fmt"

// PrintDicePairs erwartet eine Augensumme und gibt alle Würfe mit zwei
// Würfeln aus, die diese Summe ergeben, z. B. "3 + 4" für die Summe `7`.
// Die beiden Würfel werden unterschieden: "3 + 4" und "4 + 3" sind zwei
// verschiedene Würfe.
func PrintDicePairs(sum int) {
	for first := 1; first <= 6; first += 1 {
		for second := 1; second <= 6; second += 1 {
			if first+second == sum {
				fmt.Printf("%d + %d\n", first, second)
			}
		}
	}
	// Verschachtelte Schleifen:
	// - Für jede Augenzahl des ersten Würfels läuft die innere Schleife
	//   einmal komplett über alle Augenzahlen des zweiten Würfels.
	// - So kommt jeder der `6 * 6 = 36` möglichen Würfe genau einmal vor.
	// - Die Bedingung wählt die Würfe aus, deren Summe passt.
	// - Für Summen unter `2` oder über `12` gibt es keinen passenden Wurf
	//   und deshalb keine Ausgabe.
}
