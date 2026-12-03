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

func day2() {
	data, err := os.ReadFile("./data/q2.txt")
	if err != nil {
		log.Fatal(err)
	}
	content := string(data)

	d := calcDistance(content)
	fmt.Printf("Distance travelled is: %d\n", d)

	fmt.Printf("Maximum distance possible: %d\n", maximizeDist(content))
}

// PART 1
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

// PART 2
func maximizeDist(dirs string) int {
	dirCount := map[rune]int{
		'r': 0,
		'o': 0,
		'y': 0,
		'g': 0,
		'b': 0,
		'v': 0,
	}
	for _, r := range dirs {
		if _, ok := dirCount[r]; ok {
			dirCount[r]++
		}
	}
	//we always start at r, so we want to move to r to begin with
	//after that the next biggest step we can take is in reverse
	//order. I.e. v is furthest, then b, etc. If no dirs exist
	//we need to adjust the distance to the next down 1 each time.
	d := 6 * dirCount['r']
	decrement := 1
	for _, r := range "vbgyo" {
		if dirCount[r] == 0 {
			decrement++
			continue
		}
		if dirCount[r] == 1 {
			d += 6 - decrement
			decrement = 1
			continue
		}
		d = d + 6*(dirCount[r]-1) + (6 - decrement)
	}
	return d
}
