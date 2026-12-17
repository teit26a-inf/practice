package exercises

// Diese Aufgaben zerlegen Texte in Wörter, verwenden Teile von Strings
// und setzen Wörter zu einem Text zusammen. Die Texte enthalten keine Umlaute.

// CountLongWords erwartet einen Text und eine Mindestlänge und liefert,
// wie viele Wörter des Textes mindestens so lang sind.
//
// TODO
func CountLongWords(text string, minLength int) int {
	return 0
}

// ShortestWord erwartet einen Text und liefert sein kürzestes Wort. Gibt es
// mehrere kürzeste Wörter, liefert sie das erste davon. Für einen Text ohne
// Wörter liefert sie "".
//
// TODO
func ShortestWord(text string) string {
	return ""
}

// Hashtag erwartet einen Text und liefert daraus einen Hashtag: ein "#",
// gefolgt von allen Wörtern ohne Leerzeichen dazwischen, jedes Wort mit einem
// großen Anfangsbuchstaben. Der Rest jedes Wortes bleibt unverändert.
// Für "go is fun" ist das "#GoIsFun". Für einen Text ohne Wörter liefert sie "#".
//
// TODO
func Hashtag(text string) string {
	return ""
}

// Mask erwartet eine Nummer, z. B. die einer Kreditkarte, und liefert sie so,
// dass nur die letzten `4` Zeichen zu sehen sind. Alle anderen Zeichen sind
// durch "*" ersetzt: Aus "1234567890" wird "******7890".
// Nummern mit höchstens `4` Zeichen bleiben unverändert.
//
// TODO
func Mask(number string) string {
	return ""
}

// JoinWithAnd erwartet eine Liste von Namen und liefert sie als Aufzählung,
// wie man sie schreiben würde: Die Namen sind durch ", " getrennt, nur vor
// dem letzten steht " and ". Für `["Anna", "Ben", "Clara"]` ist das
// "Anna, Ben and Clara", für `["Anna", "Ben"]` ist es "Anna and Ben".
// Für einen einzigen Namen liefert sie nur diesen, für keinen Namen "".
//
// TODO
func JoinWithAnd(names []string) string {
	return ""
}
