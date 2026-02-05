package set

import (
	"fmt"
	"strings"
)

// String gibt den aktuellen Satzstand als String zurück.
// Die Ausgaben besteht dabei aus drei Zeilen:
// Obere Zeile für Spieler 1: Anzahl der gewonnenen Spiele und aktueller Punktestand.
// Mittlere Zeile: Trennlinie.
// Untere Zeile für Spieler 2: Anzahl der gewonnenen Spiele und aktueller Punktestand.
func (s Set) String() string {
	// Hinweis:
	// Verwenden Sie fmt.Sprintf, um die Anzahl der gewonnenen Spiele
	// und die Punktestände der Spieler zu formatieren.
	// Verwenden Sie strings.Join, um die drei Zeilen zu einer einzigen
	// String-Ausgabe zusammenzufügen.
	lines := []string{
		fmt.Sprintf("%2d %s", s.CurrentGamesP1(), s.CurrentGame().ScoreP1()),
		"-----",
		fmt.Sprintf("%2d %s", s.CurrentGamesP2(), s.CurrentGame().ScoreP2()),
	}
	return strings.Join(lines, "\n") + "\n"
}
