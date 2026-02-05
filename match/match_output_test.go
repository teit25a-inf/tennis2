package match

import "fmt"

func ExampleMatch_String() {
	m := New()
	fmt.Println(m.String())

	m.IncreaseScoreP1()
	m.IncreaseScoreP2()
	m.IncreaseScoreP1()
	m.IncreaseScoreP1()
	fmt.Println(m.String())

	m.IncreaseScoreP1()
	fmt.Println(m.String())

	// P1 gewinnt weitere 5 Spiele, so dass er den Satz gewinnt.
	for i := 0; i < 5; i++ {
		m.IncreaseScoreP1()
		m.IncreaseScoreP1()
		m.IncreaseScoreP1()
		m.IncreaseScoreP1()
	}
	fmt.Println(m.String())

	// Output:
	//  0  0
	// -----
	//  0  0
	//
	//  0 40
	// -----
	//  0 15
	//
	//  1  0
	// -----
	//  0  0
	//
	//  6  0  0
	// --------
	//  0  0  0
}
