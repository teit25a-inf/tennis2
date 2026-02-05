package game

import (
	"fmt"
)

// String gibt den aktuellen Punktestand des Spiels als String zurück.
// Die Ausgabe erfolgt dreizeilig, wobei die erste Zeile den Punktestand von Spieler 1,
// die zweite Zeile eine Trennline und die dritte Zeile den Punktestand von Spieler 2 enthält.
func (g Game) String() string {
	// Verwenden Sie fmt.Sprintf und die Methoden ScoreP1 und ScoreP2.
	return fmt.Sprintf("%s\n--\n%s\n", g.ScoreP1(), g.ScoreP2())
}

// Score gibt den String für den Punktestand von Spieler 1 zurück.
// Dies kann " 0", "15", "30", "40", " A", "  " oder " G" sein.
func (g Game) ScoreP1() string {
	// Hinweis:
	// Verwenden Sie if-Anweisungen und/oder switch-Anweisungen,
	// um den korrekten String für den Punktestand zurückzugeben.
	if g.P1Wins() {
		return " G"
	}
	if g.AdvantageP1() {
		return " A"
	}
	if g.Deuce() {
		return "40"
	}
	if g.AdvantageP2() {
		return "  "
	}
	switch g.p1 {
	case 0:
		return " 0"
	case 1:
		return "15"
	case 2:
		return "30"
	case 3:
		return "40"
	}

	return ""
}

// ScoreP2 gibt den String für den Punktestand von Spieler 2 zurück.
// Dies kann " 0", "15", "30", "40", " A", "  " oder " G" sein.
func (g Game) ScoreP2() string {
	// Verwenden Sie if-Anweisungen und/oder switch-Anweisungen,
	// um den korrekten String für den Punktestand zurückzugeben.
	if g.P2Wins() {
		return " G"
	}
	if g.AdvantageP2() {
		return " A"
	}
	if g.Deuce() {
		return "40"
	}
	if g.AdvantageP1() {
		return "  "
	}
	switch g.p2 {
	case 0:
		return " 0"
	case 1:
		return "15"
	case 2:
		return "30"
	case 3:
		return "40"
	}

	return ""
}
