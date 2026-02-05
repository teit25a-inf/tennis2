package set

import (
	"tennis/game"
)

type Set struct {
	games []game.Game
}

// New erstellt einen neuen Tennis-Satz.
// Der Satz beginnt mit einem neuen Spiel.
func New() Set {
	return Set{games: []game.Game{game.New()}}
}

// CurrentGameNo gibt die Nummer des aktuellen Spiels im Satz zurück.
func (s Set) CurrentGameNo() int {
	return len(s.games)
}

// CurrentGame gibt das aktuelle Spiel im Satz zurück.
func (s Set) CurrentGame() *game.Game {
	return &s.games[s.CurrentGameNo()-1]
}

// IncreaseScoreP1 erhöht den Punktestand von Spieler 1 im aktuellen Spiel.
// Wenn das aktuelle Spiel von Spieler 1 gewonnen wurde, wird ein neues Spiel hinzugefügt.
func (s *Set) IncreaseScoreP1() {
	s.CurrentGame().IncreaseScoreP1()
	if s.CurrentGame().P1Wins() {
		s.games = append(s.games, game.New())
	}
}

// IncreaseScoreP2 erhöht den Punktestand von Spieler 2 im aktuellen Spiel.
// Wenn das aktuelle Spiel von Spieler 2 gewonnen wurde, wird ein neues Spiel hinzugefügt.
func (s *Set) IncreaseScoreP2() {
	s.CurrentGame().IncreaseScoreP2()
	if s.CurrentGame().P2Wins() {
		s.games = append(s.games, game.New())
	}
}

// CurrentGamesP1 gibt die Anzahl der gewonnenen Spiele von Spieler 1 im Satz zurück.
func (s Set) CurrentGamesP1() int {
	count := 0
	for _, g := range s.games {
		if g.P1Wins() {
			count++
		}
	}
	return count
}

// CurrentGamesP2 gibt die Anzahl der gewonnenen Spiele von Spieler 2 im Satz zurück.
func (s Set) CurrentGamesP2() int {
	count := 0
	for _, g := range s.games {
		if g.P2Wins() {
			count++
		}
	}
	return count
}

// P1Wins überprüft, ob Spieler 1 den Satz gewonnen hat.
func (s Set) P1Wins() bool {
	return s.CurrentGamesP1() >= 6 && s.CurrentGamesP2() <= 4 || s.CurrentGamesP1() == 7
}

// P2Wins überprüft, ob Spieler 2 den Satz gewonnen hat.
func (s Set) P2Wins() bool {
	return s.CurrentGamesP2() >= 6 && s.CurrentGamesP1() <= 4 || s.CurrentGamesP2() == 7
}
