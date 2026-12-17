package examples

// Diese Datei enthält Beispiele für Verzweigungen mit `if`, `else if`
// und `switch`. Die Bedingungen prüfen Bereiche, verknüpfen mehrere
// Vergleiche oder unterscheiden einzelne Werte.

// ShippingCost erwartet das Gewicht eines Pakets in Gramm und liefert
// die Versandkosten in Cent: bis `1000` Gramm `499` Cent, bis `5000` Gramm
// `699` Cent und darüber `999` Cent.
func ShippingCost(grams int) int {
	if grams <= 1000 {
		return 499
	} else if grams <= 5000 {
		return 699
	} else {
		return 999
	}
	// Stufen mit `else if`:
	// - Die Bedingungen werden von oben nach unten geprüft.
	//   Der erste Zweig, dessen Bedingung zutrifft, liefert das Ergebnis.
	// - Die zweite Bedingung braucht keine untere Grenze: Sie wird nur
	//   geprüft, wenn das Paket schwerer als `1000` Gramm ist.
	// - `<=` legt fest, dass ein Paket mit genau `1000` Gramm noch
	//   zur günstigeren Stufe gehört.
	// - Der `else`-Zweig fängt alle übrigen Fälle ab.
}

// IsWeekend erwartet den englischen Namen eines Wochentags, z. B. "Monday",
// und liefert `true`, falls es "Saturday" oder "Sunday" ist.
func IsWeekend(day string) bool {
	return day == "Saturday" || day == "Sunday"
	// Bedingungen mit "oder" verknüpfen:
	// - `||` bedeutet "oder": Das Ergebnis ist `true`, wenn mindestens
	//   eine der beiden Teilbedingungen zutrifft.
	// - Jede Teilbedingung ist ein vollständiger Vergleich.
	//   `day == "Saturday" || "Sunday"` ist in Go kein gültiger Ausdruck.
	// - Eine Bedingung ist ein Wert vom Typ `bool` und kann deshalb
	//   ohne `if` direkt zurückgegeben werden.
}

// IsOpen erwartet einen Wochentag wie `IsWeekend` und eine volle Stunde
// von `0` bis `23`. Sie liefert `true`, falls ein Laden zu dieser Zeit
// geöffnet hat: werktags ab `8` Uhr und bis vor `20` Uhr.
func IsOpen(day string, hour int) bool {
	return !IsWeekend(day) && hour >= 8 && hour < 20
	// Bedingungen mit "und" und "nicht" verknüpfen:
	// - `&&` bedeutet "und": Das Ergebnis ist nur `true`, wenn alle
	//   Teilbedingungen zutreffen.
	// - `!` bedeutet "nicht" und kehrt einen Wahrheitswert um.
	// - Ein Bereich wie "ab 8 und bis vor 20" braucht zwei Vergleiche,
	//   eine untere und eine obere Grenze.
	// - `IsWeekend` wird wiederverwendet, statt die Namen der
	//   Wochentage hier noch einmal zu vergleichen.
}

// Season erwartet die Nummer eines Monats von `1` bis `12` und liefert
// die Jahreszeit: "winter", "spring", "summer" oder "autumn".
// Für alle anderen Zahlen liefert sie "unknown".
func Season(month int) string {
	switch month {
	case 12, 1, 2:
		return "winter"
	case 3, 4, 5:
		return "spring"
	case 6, 7, 8:
		return "summer"
	case 9, 10, 11:
		return "autumn"
	default:
		return "unknown"
	}
	// Einzelne Werte unterscheiden mit `switch`:
	// - `switch month` vergleicht `month` der Reihe nach mit den Werten
	//   hinter `case`. Der erste passende Fall wird ausgeführt.
	// - Ein Fall kann mehrere Werte haben, durch Kommas getrennt.
	// - `default` fängt alle Werte ab, die in keinem Fall vorkommen.
	// - Mit `if` und `||` ginge es auch, wäre aber länger:
	//   `if month == 12 || month == 1 || month == 2 { ... }`.
}
