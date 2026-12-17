package exercises

// Diese Aufgaben werten die Schritte aus, die ein Schrittzähler an
// aufeinanderfolgenden Tagen gezählt hat, z. B. `[8500, 12000, 4300]`.
// Das erste Element gehört zu Tag 1, das zweite zu Tag 2 usw.
// Ein Tagesziel ist erreicht, wenn mindestens so viele Schritte gezählt wurden.

// TotalSteps erwartet eine Liste von Tagesschritten und liefert ihre Summe.
//
// TODO
func TotalSteps(steps []int) int {
	return 0
}

// AverageSteps erwartet eine Liste von Tagesschritten und liefert den
// Durchschnitt pro Tag, abgerundet auf eine ganze Zahl.
// Für eine leere Liste liefert sie `0`.
//
// TODO
func AverageSteps(steps []int) int {
	return 0
}

// GoalDays erwartet eine Liste von Tagesschritten und ein Tagesziel und
// liefert, an wie vielen Tagen das Ziel erreicht wurde.
//
// TODO
func GoalDays(steps []int, goal int) int {
	return 0
}

// AlwaysReached erwartet eine Liste von Tagesschritten und ein Tagesziel
// und liefert `true`, falls das Ziel an jedem Tag erreicht wurde.
// Für eine leere Liste liefert sie `true`, weil es dann keinen Tag gibt,
// an dem das Ziel verfehlt wurde.
//
// TODO
func AlwaysReached(steps []int, goal int) bool {
	return false
}

// BestDay erwartet eine nicht leere Liste von Tagesschritten und liefert die
// Nummer des Tages mit den meisten Schritten. Die Tage werden ab `1` gezählt.
// Haben mehrere Tage gleich viele Schritte, zählt der erste davon.
//
// TODO
func BestDay(steps []int) int {
	return 0
}

// MissingSteps erwartet eine Liste von Tagesschritten und ein Tagesziel und
// liefert eine neue Liste, die für jeden Tag angibt, wie viele Schritte
// zum Ziel gefehlt haben. An Tagen, an denen das Ziel erreicht wurde,
// fehlen `0` Schritte.
//
// TODO
func MissingSteps(steps []int, goal int) []int {
	return []int{}
}

// GoalDayNumbers erwartet eine Liste von Tagesschritten und ein Tagesziel
// und liefert eine neue Liste mit den Nummern der Tage, an denen das Ziel
// erreicht wurde. Die Tage werden ab `1` gezählt.
//
// TODO
func GoalDayNumbers(steps []int, goal int) []int {
	return []int{}
}

// LongestStreak erwartet eine Liste von Tagesschritten und ein Tagesziel
// und liefert die größte Anzahl aufeinanderfolgender Tage, an denen das
// Ziel erreicht wurde. Für `[9000, 4000, 8000, 11000, 10000, 3000]` und das
// Ziel `8000` ist das `3`, nämlich Tag 3 bis Tag 5.
//
// TODO
func LongestStreak(steps []int, goal int) int {
	return 0
}
