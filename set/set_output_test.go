package tennis

import (
	"fmt"
)

func ExampleSet_String() {
	s := New()
	fmt.Println(s.String())

	s.ScoreP1()
	s.ScoreP1()
	s.ScoreP2()
	fmt.Println(s.String())

	s.ScoreP1()
	s.ScoreP1()
	fmt.Println(s.String())

	// Output:
	//  0  0
	// -----
	//  0  0
	//
	//  0 30
	// -----
	//  0  0
	//
	//  1  G
	// -----
	//  0  0
}
