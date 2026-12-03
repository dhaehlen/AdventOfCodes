package main

import (
	"fmt"
	"log"
	"os"
)

//Day 2 #########################################################
// We can map the distance from any letter to the next letter in a
// grid. From here we can see the distance from where we are to
// where we want to go.

// Pick the row by your starting letter and the column is the
// distance to the next letter the drone must travel.

// | |r|o|y|g|b|v|
// |r|6|1|2|3|4|5|
// |o|5|6|1|2|3|4|
// |y|4|5|6|1|2|3|
// |g|3|4|5|6|1|2|
// |b|2|3|4|5|6|1|
// |v|1|2|3|4|5|6|

func calcDistance(dirs string) int {
	index := map[string]int{
		"r": 0,
		"o": 1,
		"y": 2,
		"g": 3,
		"b": 4,
		"v": 5,
	}
	n := 6 //n x n matrix
	distanceMap := []int{
		6, 1, 2, 3, 4, 5,
		5, 6, 1, 2, 3, 4,
		4, 5, 6, 1, 2, 3,
		3, 4, 5, 6, 1, 2,
		2, 3, 4, 5, 6, 1,
		1, 2, 3, 4, 5, 6,
	}

	d := 0
	curr := 'r'
	for _, r := range dirs {
		if _, ok := index[string(r)]; ok {
			d = d + distanceMap[index[string(curr)]*n+index[string(r)]]
			curr = r
		}
	}
	return d
}

func day2() {
	data, err := os.ReadFile("./data/q2.txt")
	if err != nil {
		log.Fatal(err)
	}
	content := string(data)

	d := calcDistance(content)
	fmt.Printf("Distance travelled is: %d", d)
}
