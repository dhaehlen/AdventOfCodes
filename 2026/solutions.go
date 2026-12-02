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

func main() {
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
		//fmt.Println(line)
		counts[line]++
	}

	//fmt.Println("Counts:", counts)

	// Convert to Lists
	list := make([]numCount, 0, len(counts))
	for n, c := range counts {
		list = append(list, numCount{num: n, count: c})
	}

	// Sort
	slices.SortFunc(list, func(a, b numCount) int {
		return cmp.Compare(b.count, a.count)
	})

	// Multiply top 3
	var ans int = 1
	for i := range 3 {
		v, err := strconv.Atoi(list[i].num)
		if err != nil {
			fmt.Println(err)
		}
		ans = ans * v
	}

	fmt.Println(ans)
}
