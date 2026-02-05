package set

import (
	"fmt"
	"tennis/game"
)

func ExampleSet_CurrentGameNo() {
	s := New()
	fmt.Println(s.CurrentGameNo())

	s.games = append(s.games, game.New())
	fmt.Println(s.CurrentGameNo())

	// Output:
	// 1
	// 2
}

func ExampleSet_CurrentGame() {
	s := New()
	fmt.Println(s.CurrentGame().ScoreP1())
	fmt.Println(s.CurrentGame().ScoreP2())

	s.CurrentGame().IncreaseScoreP1()
	fmt.Println(s.CurrentGame().ScoreP1())
	fmt.Println(s.CurrentGame().ScoreP2())

	s.games = append(s.games, game.New())
	fmt.Println(s.CurrentGame().ScoreP1())
	fmt.Println(s.CurrentGame().ScoreP2())

	// Output:
	//  0
	//  0
	// 15
	//  0
	//  0
	//  0
}

func ExampleSet_P1Wins() {
	s := New()
	fmt.Println(s.P1Wins())

	// P1 gewinnt 6 Spiele in Folge zu Null.
	for i := 0; i < 6; i++ {
		s.IncreaseScoreP1()
		s.IncreaseScoreP1()
		s.IncreaseScoreP1()
		s.IncreaseScoreP1()
	}
	fmt.Println(s.P1Wins())

	// Output:
	// false
	// true
}
