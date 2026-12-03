package main

import (
	"fmt"
	"testing"
)

func TestDay2P1(t *testing.T) {
	tests := []struct {
		tc  string
		ans int
	}{
		{"roygbv", 11},
		{"vbgyor", 30},
		{"vvvvvv", 35},
	}

	for _, tc := range tests {
		t.Run(fmt.Sprintf("Case %s", tc.tc), func(t *testing.T) {
			if d := calcDistance(tc.tc); d != tc.ans {
				t.Errorf("Expected %d got %d", tc.ans, d)
			}
		})
	}
}

func TestDay2P2(t *testing.T) {
	tests := []struct {
		dirs    string
		maxDist int
	}{
		{"vrvbvg", 33},
		{"groovyyoyo", 55},
		{"roygbvroygbvroygbv", 103},
		{"r", 6},
		{"v", 5},
		{"vv", 11},
		{"rv", 11},
		{"b", 4},
		{"o", 1},
		{"vbgyo", 25},
		{"gg", 9},
	}

	for _, tc := range tests {
		t.Run(fmt.Sprintf("Case: %s", tc.dirs), func(t *testing.T) {
			if got := maximizeDist(tc.dirs); got != tc.maxDist {
				t.Errorf("Case %s expected %d got %d", tc.dirs, tc.maxDist, got)
			}
		})
	}
}
