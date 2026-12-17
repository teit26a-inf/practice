package exercises

// Diese Aufgaben drehen sich um die Lautstärke eines Lautsprechers,
// die von `0` (stumm) bis `100` (maximal) reicht.

// Clamp erwartet eine Zahl und die Grenzen eines Bereichs mit `low <= high`.
// Liegt die Zahl im Bereich, liefert sie die Zahl selbst. Sonst liefert sie
// die Grenze, die der Zahl am nächsten liegt: Für `120` und den Bereich
// von `0` bis `100` ist das `100`, für `-5` ist es `0`.
//
// TODO
func Clamp(value int, low int, high int) int {
	return 0
}

// ChangeVolume erwartet eine Lautstärke von `0` bis `100` und eine Änderung,
// z. B. `10` für lauter oder `-10` für leiser. Sie liefert die neue
// Lautstärke, die nie unter `0` oder über `100` liegt.
//
// TODO
func ChangeVolume(volume int, change int) int {
	return 0
}
