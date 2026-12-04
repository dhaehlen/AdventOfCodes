package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"
)

func Day3Part1() {
	str, d, err := flatten("./data/q3.txt")
	if err != nil {
		log.Fatal(err)
	}
	sqrs := sqrCounter(str, d)
	fmt.Printf("The numbers of squares in this forest is: %d \n", sqrs)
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
						x1 := i1 / d
						y1 := i1 % d
						x2 := i2 / d
						y2 := i2 % d
						x3 := bl / d
						y3 := bl % d
						x4 := br / d
						y4 := br % d
						fmt.Printf("%d, %d, %d, %d\n", i1, i2, bl, br)
						fmt.Printf("(%d, %d), (%d, %d)\n(%d, %d), (%d, %d)\n\n", x1, y1, x2, y2, x3, y3, x4, y4)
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
