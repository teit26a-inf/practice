package examples

// Diese Datei enthält Beispiele, die einen Text in Wörter zerlegen, Teile
// eines Strings verwenden oder Wörter zu einem Text zusammensetzen.
// Viele Aufgaben dieser Art erleichtern Funktionen aus dem Paket `strings`
// der Standardbibliothek. Die Texte enthalten keine Umlaute.

import "strings"

// Initials erwartet einen Namen aus einem oder mehreren Wörtern und liefert
// die Anfangsbuchstaben der Wörter als Großbuchstaben, jeweils mit einem
// Punkt: Für "Ada Lovelace" ist das "A.L.". Die Wörter sind durch
// Leerzeichen getrennt.
func Initials(name string) string {
	result := ""
	for _, word := range strings.Fields(name) {
		result += strings.ToUpper(word[:1]) + "."
	}
	return result
	// Einen Text in Wörter zerlegen:
	// - `strings.Fields` zerlegt einen String an den Leerzeichen und liefert
	//   die Wörter als Liste von Strings. Mehrere Leerzeichen hintereinander
	//   stören dabei nicht.
	// - Über diese Liste läuft die Schleife wie über jede andere Liste.
	// - `word[:1]` ist der Teil des Strings vom Anfang bis vor die Position
	//   `1`, also der erste Buchstabe, und zwar als String.
	// - `strings.ToUpper` liefert einen String in Großbuchstaben.
}

// LongestWord erwartet einen Text und liefert sein längstes Wort. Gibt es
// mehrere längste Wörter, liefert sie das erste davon. Für einen Text ohne
// Wörter liefert sie "".
func LongestWord(text string) string {
	longest := ""
	for _, word := range strings.Fields(text) {
		if len(word) > len(longest) {
			longest = word
		}
	}
	return longest
	// Muster "Größtes Element" für eine Eigenschaft:
	// - Verglichen werden nicht die Wörter selbst, sondern ihre Längen.
	// - Das Ergebnis kann hier mit "" starten, weil jedes Wort länger ist.
	//   Dadurch ist der Text ohne Wörter schon abgedeckt.
	// - `>` statt `>=` sorgt dafür, dass bei gleicher Länge das erste Wort bleibt.
}

// Abbreviate erwartet einen Text und eine Höchstlänge `maxLength >= 3`.
// Ist der Text höchstens so lang, liefert sie ihn unverändert. Sonst kürzt
// sie ihn so, dass er mit "..." endet und genau `maxLength` Zeichen lang ist:
// Für "Programming" und `8` ist das "Progr...".
func Abbreviate(text string, maxLength int) string {
	if len(text) <= maxLength {
		return text
	}
	return text[:maxLength-3] + "..."
	// Teile eines Strings:
	// - `text[:n]` liefert die ersten `n` Zeichen, `text[n:]` alles ab der
	//   Position `n`. Die Zählung beginnt wie bei Listen bei `0`.
	// - Von der Höchstlänge gehen `3` Zeichen für "..." ab.
	// - `len` und die Positionen zählen genau genommen Bytes, nicht Zeichen.
	//   Bei Texten ohne Umlaute ist das dasselbe.
}

// JoinWords erwartet eine Liste von Wörtern und liefert einen String, in dem
// die Wörter durch ", " getrennt sind: Für `["apples", "pears", "plums"]`
// ist das "apples, pears, plums".
func JoinWords(words []string) string {
	result := ""
	for i, word := range words {
		if i > 0 {
			result += ", "
		}
		result += word
	}
	return result
	// Trennzeichen zwischen Elementen:
	// - Zwischen drei Wörtern stehen nur zwei Trennzeichen.
	//   Ein Trennzeichen nach jedem Wort wäre eines zu viel.
	// - Deshalb wird das Trennzeichen vor jedem Wort außer dem ersten
	//   angehängt, also nur für `i > 0`.
	// - Dasselbe erledigt `strings.Join(words, ", ")` aus der Standardbibliothek.
}
