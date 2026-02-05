package match

import "tennis/set"

type Match struct {
	sets []set.Set
}

// New erstellt ein neues Tennis-Match.
// Das Match beginnt mit einem neuen Satz.
func New() Match {
	return Match{sets: []set.Set{set.New()}}
}

// CurrentSetNo gibt die Nummer des aktuellen Satzes im Match zurück.
func (m Match) CurrentSetNo() int {
	return len(m.sets)
}

// CurrentSet gibt den aktuellen Satz im Match zurück.
func (m Match) CurrentSet() *set.Set {
	return &m.sets[m.CurrentSetNo()-1]
}

// IncreaseScoreP1 erhöht den Punktestand von Spieler 1 im aktuellen Spiel.
// Wenn Spieler 1 den aktuellen Satz gewinnt, wird ein neuer Satz hinzugefügt.
func (m *Match) IncreaseScoreP1() {
	m.sets[m.CurrentSetNo()-1].IncreaseScoreP1()
	if m.CurrentSet().P1Wins() {
		m.sets = append(m.sets, set.New())
	}
}

// IncreaseScoreP2 erhöht den Punktestand von Spieler 2 im aktuellen Spiel.
// Wenn Spieler 2 den aktuellen Satz gewinnt, wird ein neuer Satz hinzugefügt.
func (m *Match) IncreaseScoreP2() {
	m.sets[m.CurrentSetNo()-1].IncreaseScoreP2()
	if m.CurrentSet().P2Wins() {
		m.sets = append(m.sets, set.New())
	}
}
