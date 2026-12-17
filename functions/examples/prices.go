package examples

// Diese Datei enthält Funktionen für Preise, die als ganze Zahl in Cent
// gespeichert sind, z. B. `1234` für 12,34 Euro. Mit ganzen Zahlen gibt es
// keine Rundungsfehler, wie sie bei Kommazahlen auftreten können.
// Die Funktionen zeigen, wie eine Aufgabe auf mehrere Funktionen verteilt
// wird: Die erste rechnet, die zweite erstellt einen Text, die dritte gibt
// ihn aus.

import "fmt"

// SplitCents erwartet einen Betrag `cents >= 0` und liefert zwei Ergebnisse:
// die vollen Euro und die übrigen Cent. Für `1234` sind das `12` und `34`.
func SplitCents(cents int) (int, int) {
	return cents / 100, cents % 100
	// Eine Funktion mit zwei Ergebnissen:
	// - Die Typen der Ergebnisse stehen in Klammern hinter den Parametern.
	// - `return` liefert beide Werte, durch ein Komma getrennt.
	// - `/` teilt ganze Zahlen ohne Rest, `%` liefert genau diesen Rest.
	// - Beim Aufruf werden beide Ergebnisse in zwei Variablen gespeichert:
	//   `euros, rest := SplitCents(1234)`.
}

// FormatPrice erwartet einen Betrag `cents >= 0` und liefert ihn als Text
// mit zwei Nachkommastellen und der Währung, z. B. "12.34 EUR" für `1234`.
func FormatPrice(cents int) string {
	euros, rest := SplitCents(cents)
	return fmt.Sprintf("%d.%02d EUR", euros, rest)
	// Rechnen und Darstellen trennen:
	// - Die Rechnung steckt in `SplitCents`, diese Funktion kümmert sich
	//   nur um die Darstellung.
	// - `fmt.Sprintf` funktioniert wie `fmt.Printf`, gibt den Text aber
	//   nicht aus, sondern liefert ihn als String zurück.
	// - `%02d` schreibt eine Zahl mit mindestens zwei Stellen und füllt
	//   vorne mit `0` auf. So erscheinen `105` Cent als "1.05 EUR"
	//   und nicht als "1.5 EUR".
}

// PrintReceiptLine erwartet den Namen eines Artikels und seinen Preis in
// Cent und gibt eine Zeile eines Kassenbons aus, z. B. "coffee: 2.50 EUR".
func PrintReceiptLine(item string, cents int) {
	fmt.Println(item + ": " + FormatPrice(cents))
	// Eine Funktion ohne Ergebnis:
	// - Hinter den Parametern steht kein Typ, die Funktion liefert nichts zurück.
	//   Ihre Wirkung ist die Ausgabe auf der Konsole.
	// - Den Preis formatiert sie nicht selbst, sondern ruft dafür `FormatPrice` auf.
	// - Wer nur den Text braucht, z. B. für einen Test oder eine Datei,
	//   ruft `FormatPrice` direkt auf.
}
