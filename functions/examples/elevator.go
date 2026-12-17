package examples

// Diese Datei zeigt kleine Hilfsfunktionen, die andere Funktionen verwenden,
// am Beispiel eines Aufzugs, der zwischen den Stockwerken eines Hauses fährt.
// Die Stockwerke sind nummeriert, das Erdgeschoss ist `0`, der Keller `-1`.

// Abs erwartet eine Zahl und liefert ihren Betrag, also die Zahl ohne
// Vorzeichen: Für `-3` und für `3` ist das Ergebnis jeweils `3`.
func Abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
	// Eine Hilfsfunktion:
	// - Sie löst eine kleine, allgemeine Aufgabe, die in vielen anderen
	//   Funktionen vorkommen kann.
	// - Der Sonderfall wird zuerst behandelt und mit `return` beendet.
	//   Die letzte Zeile wird nur für Zahlen ab `0` erreicht.
	// - `-n` kehrt das Vorzeichen um. Aus einer negativen Zahl wird so
	//   eine positive.
}

// Floors erwartet zwei Stockwerke und liefert, wie viele Stockwerke der
// Aufzug zwischen ihnen zurücklegt, egal in welche Richtung er fährt.
// Von `2` nach `5` und von `5` nach `2` sind es jeweils `3` Stockwerke.
func Floors(from int, to int) int {
	return Abs(to - from)
	// Eine Hilfsfunktion verwenden:
	// - Die Differenz `to - from` ist negativ, wenn der Aufzug nach unten fährt.
	// - `Abs` macht daraus die Anzahl der Stockwerke. Eine eigene
	//   Verzweigung ist hier nicht nötig.
}

// RideSeconds erwartet zwei Stockwerke und liefert die Dauer einer Fahrt
// zwischen ihnen in Sekunden: `3` Sekunden pro Stockwerk und zusätzlich
// `10` Sekunden für das Öffnen und Schließen der Türen.
// Sind beide Stockwerke gleich, fährt der Aufzug nicht, und die Dauer ist `0`.
func RideSeconds(from int, to int) int {
	if from == to {
		return 0
	}
	return Floors(from, to)*3 + 10
	// Eine Aufgabe in Teilaufgaben zerlegen:
	// - Die Frage "Wie viele Stockwerke?" beantwortet schon `Floors`.
	//   Diese Funktion muss nur noch daraus die Dauer berechnen.
	// - Der Name `Floors(from, to)` sagt, was gemeint ist.
	//   `Abs(to - from)` an derselben Stelle wäre schwerer zu verstehen.
	// - Der Sonderfall steht wie in `Abs` am Anfang.
}
