package examples

// Diese Datei enthält Beispiele für Schleifen über eine Liste von Preisen
// in Cent, z. B. die Artikel in einem Warenkorb. Jede Funktion zeigt ein
// Muster, das sich auf viele andere Listen übertragen lässt.
// Die Erklärungen beschreiben die Muster deshalb allgemein.

// Total erwartet eine Liste von Preisen und liefert ihre Summe.
// Für eine leere Liste ist die Summe `0`.
func Total(prices []int) int {
	total := 0
	for _, price := range prices {
		total += price
	}
	return total
	// Muster "Summe":
	// - Vor der Schleife: eine Variable für das Ergebnis, die mit `0` startet.
	// - In der Schleife: jedes Element dazuaddieren.
	// - Nach der Schleife: das Ergebnis zurückgeben.
	// - `range prices` liefert in jedem Durchlauf den Index und das Element.
	//   Der Index wird hier nicht gebraucht und mit `_` verworfen.
}

// CountAbove erwartet eine Liste von Preisen und eine Grenze und liefert,
// wie viele Preise über der Grenze liegen.
func CountAbove(prices []int, limit int) int {
	count := 0
	for _, price := range prices {
		if price > limit {
			count += 1
		}
	}
	return count
	// Muster "Zählen mit Bedingung":
	// - Aufbau wie bei der Summe, aber die Variable wird nur um `1` erhöht,
	//   wenn die Bedingung für das Element zutrifft.
	// - Die Grenze ist ein Parameter. So funktioniert dieselbe Funktion
	//   für `1000` Cent genauso wie für `500` Cent.
}

// HasFreeItem erwartet eine Liste von Preisen und liefert `true`, falls
// mindestens ein Artikel kostenlos ist, also den Preis `0` hat.
func HasFreeItem(prices []int) bool {
	for _, price := range prices {
		if price == 0 {
			return true
		}
	}
	return false
	// Muster "Gibt es ein Element, das ...?":
	// - Sobald ein passendes Element gefunden ist, steht die Antwort fest.
	//   `return true` beendet die Schleife und die Funktion sofort.
	// - `false` steht erst nach der Schleife fest, wenn alle Elemente
	//   geprüft wurden.
	// - Ein `else` mit `return false` in der Schleife wäre falsch: Dann würde
	//   nur das erste Element geprüft.
}

// MostExpensive erwartet eine Liste von Preisen und liefert den höchsten.
// Für eine leere Liste liefert sie `0`.
func MostExpensive(prices []int) int {
	if len(prices) == 0 {
		return 0
	}
	highest := prices[0]
	for _, price := range prices {
		if price > highest {
			highest = price
		}
	}
	return highest
	// Muster "Größtes Element":
	// - Die Variable für das Ergebnis startet mit dem ersten Element.
	//   Das gibt es nur in einer nicht leeren Liste, deshalb wird der Fall
	//   der leeren Liste vorher behandelt.
	// - Jedes größere Element ersetzt den bisherigen Wert.
	// - Nach der Schleife enthält die Variable das größte Element.
}

// Discounted erwartet eine Liste von Preisen und einen Rabatt in Prozent
// und liefert eine neue Liste mit den reduzierten Preisen. Bruchteile von
// Cent werden abgerundet. Die ursprüngliche Liste bleibt unverändert.
func Discounted(prices []int, percent int) []int {
	result := []int{}
	for _, price := range prices {
		result = append(result, price*(100-percent)/100)
	}
	return result
	// Muster "Neue Liste aus einer Liste":
	// - Vor der Schleife: eine leere Ergebnisliste `[]int{}`.
	// - In der Schleife: für jedes Element einen neuen Wert berechnen und
	//   mit `append` anhängen. `append` liefert die verlängerte Liste,
	//   die wieder in `result` gespeichert werden muss.
	// - Die neue Liste hat genauso viele Elemente wie die ursprüngliche.
	// - Erst multiplizieren, dann teilen: `price*(100-percent)/100`.
	//   Mit `price/100*(100-percent)` gingen die Cent schon bei der ersten
	//   Division verloren.
}

// CheapItems erwartet eine Liste von Preisen und eine Grenze und liefert
// eine neue Liste mit den Preisen, die höchstens so hoch wie die Grenze
// sind. Die Reihenfolge bleibt erhalten.
func CheapItems(prices []int, limit int) []int {
	result := []int{}
	for _, price := range prices {
		if price <= limit {
			result = append(result, price)
		}
	}
	return result
	// Muster "Elemente auswählen":
	// - Aufbau wie bei der neuen Liste, aber `append` wird nur ausgeführt,
	//   wenn die Bedingung zutrifft.
	// - Die neue Liste kann deshalb kürzer sein als die ursprüngliche,
	//   auch leer.
}
