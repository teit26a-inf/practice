# Grundlagen üben

Diese Einheit enthält viele kleine Übungsaufgaben zu vier Themen:
Verzweigungen und Schleifen, Funktionen, Listen und Strings.
Zu jeder Aufgabe gibt es ein Beispiel, dessen Lösung sich übertragen lässt.

## Wie komme ich auf die Lösung?

Viele Aufgaben sehen auf den ersten Blick neu aus,
folgen aber immer wieder den gleichen Mustern.
Beispiele sind:

- "Summe aller Zahlen in einer Liste",
- "Zählen, wie viele Elemente eine Bedingung erfüllen",
- "Größtes Element in einer Liste finden",
- "Eine neue Liste aus einer bestehenden Liste erstellen",

Ziel der Aufgaben hier ist, solche Muster einzuüben und zu erkennen,
damit Sie sie in eigenen Programmen wiederverwenden können.

So können Sie vorgehen:

1. Lesen Sie die Beispiele eines Themas mit ihren Erklärungen.
   Die erste Zeile einer Erklärung sagt, was das Beispiel zeigt,
   oft ist es der Name eines Musters.
2. Lesen Sie eine Aufgabe und ihren Hinweis. Der Hinweis nennt meist
   das Beispiel, das der Aufgabe am ähnlichsten ist.
3. Übernehmen Sie den Rumpf des Beispiels und passen Sie ihn an.
   Fragen Sie sich dabei: Was ist gleich, was ist anders?
4. Prüfen Sie Ihre Lösung mit den Tests.

Innerhalb einer Datei werden die Aufgaben nach und nach etwas schwieriger:
Die ersten unterscheiden sich kaum von einem Beispiel, spätere kombinieren
mehrere Muster oder verwenden Ihre Lösungen früherer Aufgaben.

## Themen

Jedes Thema hat ein eigenes Verzeichnis mit Beispielen (`examples`) und
Aufgaben (`exercises`). Die Themen bauen aufeinander auf, die empfohlene
Reihenfolge ist die hier angegebene.

### Verzweigungen und Schleifen: [`control-flow`](control-flow)

Beispiele:

- [`examples/branches.go`](control-flow/examples/branches.go): Stufen mit
  `else if`, Bedingungen mit `||`, `&&` und `!`, Fälle mit `switch`.
- [`examples/loops.go`](control-flow/examples/loops.go): Produkt, Zählen
  mit Bedingung, Ausgabe in einer Schleife, Schleifen mit Bedingung
  (Stellen einer Zahl, Halbieren).
- [`examples/dice.go`](control-flow/examples/dice.go): verschachtelte
  Schleifen mit zwei Würfeln.

Aufgaben:

- [`exercises/branches.go`](control-flow/exercises/branches.go): Ladestand
  eines Akkus, gültige Uhrzeit, Achterbahn, Quartal, Ampelphasen.
- [`exercises/loops.go`](control-flow/exercises/loops.go): Fakultät,
  Summe von Vielfachen, FizzBuzz, Quersumme, Collatz-Folge.
- [`exercises/dice.go`](control-flow/exercises/dice.go): Würfe mit zwei
  Würfeln zählen, mit Mindestsumme, mit drei Würfeln.

### Funktionen: [`functions`](functions)

Beispiele:

- [`examples/temperatures.go`](functions/examples/temperatures.go): Formeln
  als Funktionen, Funktionen kombinieren, Ja-Nein-Fragen als Funktionen.
- [`examples/prices.go`](functions/examples/prices.go): zwei Ergebnisse,
  Text mit `fmt.Sprintf`, eine Funktion ohne Ergebnis.
- [`examples/elevator.go`](functions/examples/elevator.go): Hilfsfunktionen,
  eine Aufgabe in Teilaufgaben zerlegen.

Aufgaben:

- [`exercises/temperatures.go`](functions/exercises/temperatures.go):
  Temperaturen in die Gegenrichtung umrechnen, Fieber in Grad Fahrenheit.
- [`exercises/times.go`](functions/exercises/times.go): Uhrzeiten aufteilen
  und als Text schreiben, Ankunftszeit, eine Zeile eines Fahrplans.
- [`exercises/volume.go`](functions/exercises/volume.go): eine Zahl auf
  einen Bereich begrenzen, die Lautstärke ändern.

### Listen: [`lists`](lists)

Beispiele:

- [`examples/cart.go`](lists/examples/cart.go): Summe, Zählen mit
  Bedingung, "Gibt es ein Element, das ...?", größtes Element,
  neue Liste aus einer Liste, Elemente auswählen.
- [`examples/positions.go`](lists/examples/positions.go): Position suchen,
  mit dem Vorgänger vergleichen, zwei Listen gleichzeitig durchlaufen,
  rückwärts durchlaufen, eine Liste verändern.

Aufgaben:

- [`exercises/steps.go`](lists/exercises/steps.go): Schritte eines
  Schrittzählers auswerten, von der Summe bis zur längsten Serie von Tagen
  mit erreichtem Ziel.
- [`exercises/positions.go`](lists/exercises/positions.go): letzte Position,
  sortierte Liste erkennen, Punktestand nach jeder Runde, Quiz auswerten,
  Elemente vertauschen, eine Liste umkehren.

### Strings: [`strings`](strings)

Beispiele:

- [`examples/characters.go`](strings/examples/characters.go): Zeichen
  vergleichen, Zeichen zählen, einen neuen String aufbauen,
  "Erfüllen alle Zeichen ...?".
- [`examples/words.go`](strings/examples/words.go): einen Text in Wörter
  zerlegen, längstes Wort, Teile eines Strings, Trennzeichen zwischen Wörtern.

Aufgaben:

- [`exercises/characters.go`](strings/exercises/characters.go): Vokale
  erkennen, zählen und entfernen, Buchstaben erkennen, Konsonanten zählen,
  Benutzernamen prüfen.
- [`exercises/words.go`](strings/exercises/words.go): lange Wörter zählen,
  kürzestes Wort, Hashtag, Nummer maskieren, Aufzählung mit "and".

## Ausführen

Die Aufgaben stehen in den Kommentaren der Funktionen, die erwarteten
Ergebnisse in den zugehörigen Tests nach `// Output:`.
Die Tests einer Aufgabe schlagen fehl, bis sie gelöst ist.

Im Verzeichnis dieser Einheit (dort, wo die Datei `go.mod` liegt):

- `go test ./...`: führt alle Tests aus.
- `go test ./lists/...`: führt die Tests eines Themas aus.
- `go test ./lists/exercises -run ExampleGoalDays`: führt den Test
  einer einzelnen Aufgabe aus.
