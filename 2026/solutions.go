package main

import (
	"bufio"
	"cmp"
	"fmt"
	"log"
	"os"
	"slices"
	"strconv"
)

func main() {
	//day1()
	day2()
}

// Day 1 #########################################################
type LineReader struct {
	f *os.File
	s *bufio.Scanner
}

func NewLineReader(path string) (*LineReader, error) {
	f, err := os.Open(path)
	if err != nil {
		log.Fatal(err)
	}
	return &LineReader{f: f, s: bufio.NewScanner(f)}, nil
}

func (lr *LineReader) Next() (string, bool) {
	if lr.s.Scan() {
		return lr.s.Text(), true
	}
	return "", false
}

func (lr *LineReader) Err() error   { return lr.s.Err() }
func (lr *LineReader) Close() error { return lr.f.Close() }

type numCount struct {
	num   string
	count int
}

func day1() {
	lr, err := NewLineReader("./data/q1p1.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer lr.Close()

	if err := lr.Err(); err != nil {
		log.Fatal(err)
	}

	counts := make(map[string]int)

	// Count
	for line, err := lr.Next(); err; line, err = lr.Next() {
		counts[line]++
	}

	// Convert to Lists
	list := make([]numCount, 0, len(counts))
	for n, c := range counts {
		list = append(list, numCount{num: n, count: c})
	}

	// Sort
	slices.SortFunc(list, func(a, b numCount) int {
		return cmp.Compare(b.count, a.count)
	})

	//fmt.Println("Counts:", list)

	// Multiply top 3
	var ans int = 1
	for i := range 3 {
		v, err := strconv.Atoi(list[i].num)
		if err != nil {
			fmt.Println(err)
			v = 1
		}
		ans = ans * v
	}

	fmt.Println("Top 3 Numbers Part 1:")
	fmt.Println(ans)

	// Multiply bottom 3
	ans = 1
	for i := range 3 {
		v, err := strconv.Atoi(list[len(list)-i-1].num)
		if err != nil {
			fmt.Println(err)
			v = 1
		}
		ans = ans * v
	}

	fmt.Println("Bottom 3 Numbers Part 2:")
	fmt.Println(ans)
}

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
