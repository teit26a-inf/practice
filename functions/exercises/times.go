package exercises

// Diese Aufgaben rechnen mit Uhrzeiten, die als Minuten seit Mitternacht
// gespeichert sind: `0` ist 00:00 Uhr, `90` ist 01:30 Uhr und `1439` ist
// 23:59 Uhr. Am Ende entsteht daraus eine Zeile für einen Fahrplan.

// SplitMinutes erwartet eine Uhrzeit in Minuten seit Mitternacht und
// liefert zwei Ergebnisse: die Stunde und die Minute.
// Für `125` sind das `2` und `5`, also 02:05 Uhr.
//
// TODO
func SplitMinutes(minutes int) (int, int) {
	return 0, 0
}

// FormatTime erwartet eine Uhrzeit in Minuten seit Mitternacht und liefert
// sie als Text mit zweistelliger Stunde und Minute, z. B. "02:05" für `125`.
//
// TODO
func FormatTime(minutes int) string {
	return ""
}

// Arrival erwartet eine Abfahrtszeit in Minuten seit Mitternacht und eine
// Fahrzeit in Minuten. Sie liefert die Ankunftszeit als Text wie
// `FormatTime`. Eine Fahrt über Mitternacht kommt am nächsten Tag an:
// Abfahrt um 23:30 Uhr und `45` Minuten Fahrzeit ergeben "00:15".
//
// TODO
func Arrival(departure int, duration int) string {
	return ""
}

// PrintConnection erwartet ein Reiseziel, eine Abfahrtszeit in Minuten seit
// Mitternacht und eine Fahrzeit in Minuten. Sie gibt eine Zeile eines
// Fahrplans mit Abfahrt und Ankunft aus, z. B. "Berlin: 07:05 - 11:20".
//
// TODO
func PrintConnection(destination string, departure int, duration int) {
}
