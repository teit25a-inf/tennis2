package match

import (
	"fmt"
	"strings"
)

// String gibt eine textuelle Darstellung des Matchs zurück.
// Die Ausgabe besteht dabei aus drei Zeilen pro Satz:
// Obere Zeile für Spieler 1: Spielstand in allen Sätzen und aktueller Punktestand im aktuellen Spiel.
// Mittlere Zeile: Trennlinie.
// Untere Zeile für Spieler 2: Spielstand in allen Sätzen und aktueller Punktestand im aktuellen Spiel.
func (m Match) String() string {
	// Hinweis:
	// Verwenden Sie fmt.Sprintf, um die Anzahl der gewonnenen Spiele
	// und die Punktestände der Spieler zu formatieren.
	// Verwenden Sie strings.Join, um die drei Zeilen zu einer einzigen
	// String-Ausgabe zusammenzufügen.
	// Sie können analog zu set/set_output.go vorgehen, allerdings müssen Sie
	// hier über alle Sätze iterieren, nicht nur über den aktuellen Satz.
	top_entries := make([]string, len(m.sets))
	bottom_entries := make([]string, len(m.sets))
	for i, s := range m.sets {
		top_entries[i] = fmt.Sprintf("%2d", s.CurrentGamesP1())
		bottom_entries[i] = fmt.Sprintf("%2d", s.CurrentGamesP2())
	}
	top_entries = append(top_entries, m.sets[m.CurrentSetNo()-1].CurrentGame().ScoreP1())
	bottom_entries = append(bottom_entries, m.sets[m.CurrentSetNo()-1].CurrentGame().ScoreP2())

	top_line := strings.Join(top_entries, " ")
	bottom_line := strings.Join(bottom_entries, " ")
	middle_line := strings.Repeat("-", len(top_line))

	return fmt.Sprintf("%s\n%s\n%s\n", top_line, middle_line, bottom_line)
}
