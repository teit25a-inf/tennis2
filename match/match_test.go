package match

import (
	"fmt"
	"tennis/set"
)

func ExampleMatch_CurrentSetNo() {
	m := New()
	fmt.Println(m.CurrentSetNo())

	m.sets = append(m.sets, set.New())
	fmt.Println(m.CurrentSetNo())

	// Output:
	// 1
	// 2
}

func ExampleMatch_IncreaseScoreP1() {
	m := New()

	fmt.Println(m.sets[0].CurrentGame().ScoreP1())
	fmt.Println(m.sets[0].CurrentGame().ScoreP2())

	m.IncreaseScoreP1()
	fmt.Println(m.sets[0].CurrentGame().ScoreP1())
	fmt.Println(m.sets[0].CurrentGame().ScoreP2())

	m.sets = append(m.sets, set.New())
	fmt.Println(m.sets[1].CurrentGame().ScoreP1())
	fmt.Println(m.sets[1].CurrentGame().ScoreP2())

	m.IncreaseScoreP1()
	fmt.Println(m.sets[1].CurrentGame().ScoreP1())
	fmt.Println(m.sets[1].CurrentGame().ScoreP2())

	// Output:
	//  0
	//  0
	// 15
	//  0
	//  0
	//  0
	// 15
	//  0
}
