package set

import (
	"fmt"
)

func ExampleSet_String() {
	s := New()
	fmt.Println(s.String())

	s.IncreaseScoreP1()
	s.IncreaseScoreP1()
	s.IncreaseScoreP2()
	fmt.Println(s.String())

	s.IncreaseScoreP1()
	s.IncreaseScoreP1()
	fmt.Println(s.String())

	// Output:
	//  0  0
	// -----
	//  0  0
	//
	//  0 30
	// -----
	//  0 15
	//
	//  1  0
	// -----
	//  0  0
}
