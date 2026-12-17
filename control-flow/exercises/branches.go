package exercises

// Diese Aufgaben üben Verzweigungen mit `if`, `else if` und `switch`
// sowie Bedingungen, die mit `&&`, `||` und `!` verknüpft sind.

// BatteryLevel erwartet den Ladestand eines Akkus in Prozent von `0` bis
// `100` und beschreibt ihn mit einem Wort: unter `10` Prozent "empty",
// unter `30` Prozent "low", unter `80` Prozent "medium" und sonst "full".
//
// TODO
func BatteryLevel(percent int) string {
	return ""
}

// IsValidTime erwartet eine Uhrzeit aus Stunde und Minute und liefert
// `true`, falls es diese Uhrzeit gibt: Die Stunde liegt zwischen `0` und
// `23`, die Minute zwischen `0` und `59`.
//
// TODO
func IsValidTime(hour int, minute int) bool {
	return false
}

// MayRide erwartet die Körpergröße eines Kindes in Zentimetern und ob es
// von einem Erwachsenen begleitet wird. Sie liefert `true`, falls das Kind
// mit der Achterbahn fahren darf: ab `140` cm immer, ab `120` cm nur in
// Begleitung eines Erwachsenen.
//
// TODO
func MayRide(height int, withAdult bool) bool {
	return false
}

// Quarter erwartet die Nummer eines Monats von `1` bis `12` und liefert
// das Quartal, zu dem er gehört: `1` für Januar bis März, `2` für April
// bis Juni usw. Für alle anderen Zahlen liefert sie `0`.
//
// TODO
func Quarter(month int) int {
	return 0
}

// NextTrafficLight erwartet die aktuelle Phase einer Ampel und liefert
// die nächste. Die Phasen folgen in dieser Reihenfolge aufeinander:
// "red", "red-yellow", "green", "yellow" und dann wieder "red".
// Für alle anderen Strings liefert sie "red", damit die Ampel in einen
// sicheren Zustand wechselt.
//
// TODO
func NextTrafficLight(light string) string {
	return ""
}
