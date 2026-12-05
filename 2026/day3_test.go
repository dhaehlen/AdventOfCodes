package main

import (
	"fmt"
	"testing"
)

func TestDay3Part1(t *testing.T) {
	tests := []struct {
		t   string
		in  string
		d   int
		out int
	}{
		{"1SQ-1", "#...#...............#...#", 5, 1},
		{"1SQ-2", ".#..#...........#..#.....", 5, 1},
		{"1SQ-3", "...........##...##.......", 5, 1},
		{"1SQ-4", "#.###.##.###.##.#.#..##.#", 5, 1},
		{"2SQ-1", "#..#.##..##.#..#", 4, 2},
		{"2SQ-2", "#...#.......#.#.....#.#.#", 5, 2},
		{"2SQ-3", "#...#...........#...#.......#...#...........#...#", 7, 2},
		{"2SQ-4", ".##...##.#.....#.##...##.", 5, 2},
		{"5SQ-1", "#.#.#.....#.#.#.....#.#.#", 5, 5},
		{"30SQ-1", "#########################", 5, 30},
	}

	for _, tc := range tests {
		t.Run(tc.t, func(t *testing.T) {
			if sqrs := sqrCounter(tc.in, tc.d); sqrs != tc.out {
				t.Errorf("%s expected %d got %d", tc.t, tc.out, sqrs)
			}
		})
	}
}

func TestDay3Part2(t *testing.T) {
	tests := []struct {
		t   string
		in  string
		d   int
		out int
	}{
		{"1SQ-1", ".#.......#.....#.......#.", 5, 1},
		{"196SQ-1", "#################################################", 7, 196},
	}

	for _, tc := range tests {
		t.Run(tc.t, func(t *testing.T) {
			if sqrs := sqrCounterV2(tc.in, tc.d); sqrs != tc.out {
				t.Errorf("%s expected %d got %d", tc.t, tc.out, sqrs)
			}
		})
	}
}

func TestFlatten(t *testing.T) {
	tests := []struct {
		in  string
		out string
		d   int
	}{
		{"./tests/flattentest.txt", "1234asdf", 4},
		{"./tests/flattentest2.txt", "1234asdf", 4},
		{"./tests/flattentest3.txt", "12345asdf", 5},
	}

	for _, tc := range tests {
		t.Run(tc.in, func(t *testing.T) {
			s, d, err := flatten(tc.in)
			if err != nil {
				t.Errorf("Error %s", err.Error())
			}
			if s != tc.out {
				t.Errorf("Expected %s got %s", tc.out, s)
			}
			if d != tc.d {
				t.Errorf("Expected %d got %d", tc.d, d)
			}
		})
	}
}

func TestRotateVector90cw(t *testing.T) {
	tests := []struct {
		vb vector
		va vector
	}{
		{vector{0, 1}, vector{-1, 0}},
		{vector{-1, 0}, vector{0, -1}},
		{vector{0, -1}, vector{1, 0}},
		{vector{3, 7}, vector{-7, 3}},
		{vector{-7, 3}, vector{-3, -7}},
		{vector{-3, -7}, vector{7, -3}},
	}

	for _, tc := range tests {
		t.Run(fmt.Sprintf("v %d, %d", tc.vb.dx, tc.vb.dy), func(t *testing.T) {
			if vr := rotateVector90cw(tc.vb); vr != tc.va {
				t.Errorf("%d, %d expected, got %d, %d", tc.va.dx, tc.va.dy, vr.dx, vr.dy)
			}
		})
	}
}
