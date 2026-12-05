package main

import (
	"bufio"
	"fmt"
	"log"
	"maps"
	"os"
	"slices"
	"strings"
)

func Day3Part1() {
	str, d, err := flatten("./data/q3.txt")
	if err != nil {
		log.Fatal(err)
	}
	sqrs := sqrCounter(str, d)
	fmt.Printf("The numbers of squares in this forest is: %d \n", sqrs)
	dmnds := sqrCounterV2(str, d)
	fmt.Printf("The number of diamonds found in this forest is: %d\n", dmnds)
}

func sqrCounter(data string, d int) int {
	//start from the left, record index where first '#' is found
	//continue to the next '#' or next line (d).
	//look up the other three corners of the square and check for a '#'
	//continue to second last index of second last row.
	sqrs := 0
	lgth := len(data)
	stop := lgth - d - 2
	for i, r := range data {
		if i%d > d-2 {
			continue
		}
		if r == '#' {
			i1 := i
			for j := i + 1; j < (d + (i/d)*d); j++ {
				if data[j] == '#' {
					i2 := j
					dist := i2 - i1
					bl := i1 + dist*d
					br := bl + dist
					if bl > lgth-1 || br > lgth-1 {
						continue
					}
					if data[bl] == '#' && data[br] == '#' {
						// x1 := i1 / d
						// y1 := i1 % d
						// x2 := i2 / d
						// y2 := i2 % d
						// x3 := bl / d
						// y3 := bl % d
						// x4 := br / d
						// y4 := br % d
						//fmt.Printf("%d, %d, %d, %d\n", i1, i2, bl, br)
						//fmt.Printf("(%d, %d), (%d, %d)\n(%d, %d), (%d, %d)\n\n", x1, y1, x2, y2, x3, y3, x4, y4)
						sqrs++
					}
				}
			}
			if i == stop {
				break
			}
		}
	}
	return sqrs
}

func sqrCounterV2(data string, d int) int {
	//Naive solution quadruple counts the squares
	//one for each corner. Basic algorithm: find the
	//coordinates of every tree. Calculate the distance
	//between a pair of trees, rotate the dx and dy by
	//90 and see if a tree exist with the new coords.
	//If one does repeat once more and check. If a tree
	//is there, a square has been found.
	sqrs := 0
	for i, r := range data {
		if r == '#' {
			p := NewPoint(i/d, i%d)
			points[p] = struct{}{}
		}
	}
	trees := slices.Collect(maps.Keys(points))
	fmt.Printf("Trees: %d", len(trees))
	for i := 0; i < len(trees); i++ {
		for j := 0; j < len(trees); j++ {
			if i == j {
				continue
			}
			p1 := trees[i]
			p2 := trees[j]
			dd := NewVectorFromPoints(p1, p2)
			if evaluateCase(p2, dd, 1) {
				sqrs++
			}
		}
	}
	return sqrs / 4
}

type point struct {
	x int
	y int
}

func NewPoint(x int, y int) point {
	return point{x: x, y: y}
}

type vector struct {
	dx int
	dy int
}

func NewVectorFromPoints(p1 point, p2 point) vector {
	return vector{dx: p2.x - p1.x, dy: p2.y - p1.y}
}

func rotateVector90cw(v vector) vector {
	//calculate new point
	//add rotation: 90 degree CW rotation matrix
	// [0  1]
	// [-1 0]
	x := v.dx*0 + v.dy*-1
	y := v.dx*1 + v.dy*0
	return vector{dx: x, dy: y}
}

var points = make(map[point]struct{})

func evaluateCase(cp point, dd vector, c int) bool {
	result := false
	if c == 3 {
		return true
	}
	dd = rotateVector90cw(dd)
	p := NewPoint(cp.x+dd.dx, cp.y+dd.dy)
	if _, ok := points[p]; ok {
		c++
		result = evaluateCase(p, dd, c)
	}
	return result
}

func flatten(path string) (string, int, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", 0, err
	}
	defer f.Close()

	var sb strings.Builder

	s := bufio.NewScanner(f)
	s.Scan()
	line := s.Text()
	lgth := len(line)
	sb.WriteString(line)

	for s.Scan() {
		line := s.Text()
		if len(line) != lgth {
			//TODO: make this an error
			fmt.Println("Warning: detected unequal line length")
		}
		sb.WriteString(line)
	}

	if err := s.Err(); err != nil {
		return "", 0, err
	}
	return sb.String(), lgth, nil
}
