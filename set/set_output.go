package tennis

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
	lines := []string{
		fmt.Sprintf("%2d %s", s.CurrentGamesP1(), s.CurrentGame().ScoreP1()),
		"-----",
		fmt.Sprintf("%2d %s", s.CurrentGamesP2(), s.CurrentGame().ScoreP2()),
	}
	return strings.Join(lines, "\n") + "\n"
}
