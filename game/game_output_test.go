package game

import "fmt"

func ExampleGame_scores1() {
	g := New()
	g.IncreaseScoreP1()
	fmt.Println(g)
	g.IncreaseScoreP1()
	fmt.Println(g)
	g.IncreaseScoreP2()
	fmt.Println(g)
	g.IncreaseScoreP1()
	fmt.Println(g)
	g.IncreaseScoreP1()
	fmt.Println(g)

	fmt.Println(g.P1Wins())
	fmt.Println(g.P2Wins())

	// Output:
	// 15
	// --
	//  0
	//
	// 30
	// --
	//  0
	//
	// 30
	// --
	// 15
	//
	// 40
	// --
	// 15
	//
	//  G
	// --
	// 15
}

func ExampleGame_scores2() {
	g := New()
	g.IncreaseScoreP1()
	g.IncreaseScoreP1()
	g.ScoreP2()
	g.ScoreP2()
	g.IncreaseScoreP1()
	g.ScoreP2()

	fmt.Println(g)

	fmt.Println(g.P1Wins())
	fmt.Println(g.P2Wins())

	// Output:
	// 40
	// --
	//  0
	//
	// false
	// false
}
