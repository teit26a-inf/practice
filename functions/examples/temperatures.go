package examples

// Diese Datei enthält Funktionen, die Temperaturen in Grad Celsius,
// Grad Fahrenheit und Kelvin umrechnen. Jede Funktion erledigt eine
// einzige Umrechnung, längere Umrechnungen setzen sich aus kürzeren zusammen.

// CelsiusToFahrenheit erwartet eine Temperatur in Grad Celsius und liefert
// sie in Grad Fahrenheit. Die Formel lautet `F = C * 9 / 5 + 32`.
func CelsiusToFahrenheit(celsius float64) float64 {
	return celsius*9/5 + 32
	// Eine Funktion, die eine Formel berechnet:
	// - Der Parameter `celsius` steht für den Wert, mit dem die Funktion
	//   rechnet. Beim Aufruf `CelsiusToFahrenheit(100)` ist er `100`.
	// - `return` liefert das Ergebnis an den Aufrufer zurück.
	// - `float64` ist der Typ für Kommazahlen. Die ganzen Zahlen `9`, `5`
	//   und `32` werden in der Rechnung mit `celsius` als Kommazahlen behandelt.
	// - Vorsicht bei der Reihenfolge: In `9 / 5 * celsius` wird zuerst
	//   `9 / 5` berechnet, und zwar als Division ganzer Zahlen. Das Ergebnis
	//   ist `1` statt `1.8`, und die Formel wäre falsch.
}

// KelvinToCelsius erwartet eine Temperatur in Kelvin und liefert sie in
// Grad Celsius. `0` Kelvin sind `-273.15` Grad Celsius.
func KelvinToCelsius(kelvin float64) float64 {
	return kelvin - 273.15
	// Kommazahlen im Quelltext:
	// - Kommazahlen werden in Go mit einem Punkt geschrieben, nicht mit
	//   einem Komma: `273.15`.
	// - Auch eine so kurze Rechnung lohnt sich als Funktion: Ihr Name sagt,
	//   was berechnet wird, und die Zahl `273.15` steht nur an einer Stelle.
}

// KelvinToFahrenheit erwartet eine Temperatur in Kelvin und liefert sie
// in Grad Fahrenheit.
func KelvinToFahrenheit(kelvin float64) float64 {
	celsius := KelvinToCelsius(kelvin)
	return CelsiusToFahrenheit(celsius)
	// Funktionen kombinieren:
	// - Statt einer neuen Formel rechnet die Funktion in zwei Schritten
	//   über Grad Celsius um und ruft dafür die beiden anderen Funktionen auf.
	// - Das Ergebnis des ersten Aufrufs ist das Argument des zweiten.
	// - Kürzer, aber gleichwertig ist
	//   `return CelsiusToFahrenheit(KelvinToCelsius(kelvin))`.
	//   Dabei wird der innere Aufruf zuerst ausgewertet.
	// - Enthielte eine der Formeln einen Fehler, müsste er nur an einer
	//   Stelle korrigiert werden.
}

// IsFever erwartet eine Körpertemperatur in Grad Celsius und liefert
// `true`, falls sie bei `38` Grad oder darüber liegt.
func IsFever(celsius float64) bool {
	return celsius >= 38
	// Eine Funktion, die eine Ja-Nein-Frage beantwortet:
	// - Ihr Ergebnis ist ein Wahrheitswert vom Typ `bool`.
	// - Der Vergleich liefert diesen Wert direkt, ein `if` ist nicht nötig.
	// - Solche Funktionen beginnen oft mit `Is` oder `Has`. In einer Bedingung
	//   lesen sie sich dann fast wie ein Satz: `if IsFever(temperature) { ... }`.
}
