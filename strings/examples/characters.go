package examples

// Diese Datei enthält Beispiele für Schleifen über die Zeichen eines Strings.
// Ein einzelnes Zeichen hat in Go den Typ `rune` und wird in einfachen
// Anführungszeichen geschrieben, z. B. `'a'` oder `'7'`.
// Die Muster sind dieselben wie bei Listen: Ein String ist eine Folge
// von Zeichen, so wie eine Liste eine Folge von Elementen ist.

// IsDigit erwartet ein Zeichen und liefert `true`, falls es eine Ziffer
// von `'0'` bis `'9'` ist.
func IsDigit(c rune) bool {
	return c >= '0' && c <= '9'
	// Zeichen vergleichen:
	// - Jedes Zeichen hat intern eine Nummer. Die Ziffern `'0'` bis `'9'`
	//   haben aufeinanderfolgende Nummern, ebenso die Buchstaben `'a'` bis
	//   `'z'` und `'A'` bis `'Z'`.
	// - Deshalb lässt sich mit `>=` und `<=` prüfen, ob ein Zeichen in
	//   einem solchen Bereich liegt.
	// - `'7'` ist ein Zeichen, `7` eine Zahl und "7" ein String.
	//   Das sind drei verschiedene Typen.
}

// CountDigitChars erwartet einen String und liefert, wie viele seiner
// Zeichen Ziffern sind. Für "R2-D2" ist das `2`.
func CountDigitChars(text string) int {
	count := 0
	for _, c := range text {
		if IsDigit(c) {
			count += 1
		}
	}
	return count
	// Muster "Zählen mit Bedingung" für Zeichen:
	// - `range text` liefert die Zeichen des Strings nacheinander,
	//   so wie `range` bei einer Liste die Elemente liefert.
	// - Der erste Wert von `range`, die Position, wird hier nicht gebraucht.
	// - Die Bedingung steckt in der Hilfsfunktion `IsDigit`.
	//   Dadurch liest sich die Schleife fast wie ein Satz.
}

// OnlyDigits erwartet einen String und liefert einen neuen String, der nur
// dessen Ziffern enthält: Aus "0621 / 123-45" wird "062112345".
func OnlyDigits(text string) string {
	result := ""
	for _, c := range text {
		if IsDigit(c) {
			result += string(c)
		}
	}
	return result
	// Muster "Neuen String aufbauen":
	// - Wie bei einer neuen Liste startet das Ergebnis leer, hier mit "".
	// - `+=` hängt einen String an einen String an. Ein einzelnes Zeichen
	//   wird dafür mit `string(c)` in einen String umgewandelt.
	// - Durch die Bedingung werden nur ausgewählte Zeichen übernommen,
	//   wie beim Auswählen von Elementen einer Liste.
}

// IsNumber erwartet einen String und liefert `true`, falls er nicht leer ist
// und nur aus Ziffern besteht, z. B. "2024", aber nicht "20 24".
func IsNumber(text string) bool {
	if text == "" {
		return false
	}
	for _, c := range text {
		if !IsDigit(c) {
			return false
		}
	}
	return true
	// Muster "Erfüllen alle Elemente ...?":
	// - Sobald ein Zeichen keine Ziffer ist, steht die Antwort `false` fest.
	// - `true` steht erst nach der Schleife fest, wenn alle Zeichen geprüft sind.
	// - Für den leeren String liefe die Schleife gar nicht, und das Ergebnis
	//   wäre `true`. Deshalb wird dieser Fall vorher behandelt.
}
