package game

import "fmt"

func ExampleGame_IncreaseScoreP1() {
	g := New()

	fmt.Println(g.p1)
	fmt.Println(g.p2)

	g.IncreaseScoreP1()
	fmt.Println(g.p1)
	fmt.Println(g.p2)

	g.IncreaseScoreP1()
	g.IncreaseScoreP1()
	g.IncreaseScoreP1()
	fmt.Println(g.p1)
	fmt.Println(g.p2)

	// Output:
	// 0
	// 0
	// 1
	// 0
	// 4
	// 0
}

func ExampleGame_IncreaseScoreP2() {
	g := New()

	fmt.Println(g.p1)
	fmt.Println(g.p2)

	g.IncreaseScoreP2()
	fmt.Println(g.p1)
	fmt.Println(g.p2)

	g.IncreaseScoreP2()
	g.IncreaseScoreP2()
	g.IncreaseScoreP2()
	fmt.Println(g.p1)
	fmt.Println(g.p2)

	// Output:
	// 0
	// 0
	// 0
	// 1
	// 0
	// 4
}

func ExampleGame_AdvantageP1() {
	g := New()

	fmt.Println(g.AdvantageP1())

	g.IncreaseScoreP1()
	g.IncreaseScoreP1()
	g.IncreaseScoreP1()
	g.IncreaseScoreP2()
	g.IncreaseScoreP2()
	g.IncreaseScoreP2()
	fmt.Println(g.AdvantageP1())

	g.IncreaseScoreP1()
	fmt.Println(g.AdvantageP1())

	g.IncreaseScoreP2()
	fmt.Println(g.AdvantageP1())

	g.IncreaseScoreP1()
	g.IncreaseScoreP1()
	fmt.Println(g.AdvantageP1())

	// Output:
	// false
	// false
	// true
	// false
	// false
}

func ExampleGame_AdvantageP2() {
	g := New()

	fmt.Println(g.AdvantageP2())

	g.IncreaseScoreP2()
	g.IncreaseScoreP2()
	g.IncreaseScoreP2()
	g.IncreaseScoreP1()
	g.IncreaseScoreP1()
	g.IncreaseScoreP1()
	fmt.Println(g.AdvantageP2())

	g.IncreaseScoreP2()
	fmt.Println(g.AdvantageP2())

	g.IncreaseScoreP1()
	fmt.Println(g.AdvantageP2())

	g.IncreaseScoreP2()
	g.IncreaseScoreP2()
	fmt.Println(g.AdvantageP2())

	// Output:
	// false
	// false
	// true
	// false
	// false
}

func ExampleGame_Deuce() {
	g := New()

	fmt.Println(g.Deuce())

	g.IncreaseScoreP1()
	g.IncreaseScoreP1()
	g.IncreaseScoreP1()
	fmt.Println(g.Deuce())

	g.IncreaseScoreP2()
	g.IncreaseScoreP2()
	g.IncreaseScoreP2()
	fmt.Println(g.Deuce())

	g.IncreaseScoreP2()
	fmt.Println(g.Deuce())

	g.IncreaseScoreP1()
	fmt.Println(g.Deuce())

	g.IncreaseScoreP1()
	g.IncreaseScoreP1()
	fmt.Println(g.Deuce())

	// Output:
	// false
	// false
	// true
	// false
	// true
	// false
}

func ExampleGame_P1Wins() {
	g := New()

	fmt.Println(g.P1Wins())

	g.IncreaseScoreP1()
	g.IncreaseScoreP1()
	g.IncreaseScoreP1()
	fmt.Println(g.P1Wins())

	g.IncreaseScoreP2()
	g.IncreaseScoreP2()
	g.IncreaseScoreP2()
	fmt.Println(g.P1Wins())

	g.IncreaseScoreP1()
	fmt.Println(g.P1Wins())

	g.IncreaseScoreP1()
	fmt.Println(g.P1Wins())

	// Output:
	// false
	// false
	// false
	// false
	// true
}

func ExampleGame_P2Wins() {
	g := New()

	fmt.Println(g.P2Wins())

	g.IncreaseScoreP2()
	g.IncreaseScoreP2()
	g.IncreaseScoreP2()
	fmt.Println(g.P2Wins())

	g.IncreaseScoreP1()
	g.IncreaseScoreP1()
	g.IncreaseScoreP1()
	fmt.Println(g.P2Wins())

	g.IncreaseScoreP2()
	fmt.Println(g.P2Wins())

	g.IncreaseScoreP2()
	fmt.Println(g.P2Wins())

	// Output:
	// false
	// false
	// false
	// false
	// true
}
