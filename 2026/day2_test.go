package main

import (
	"fmt"
	"testing"
)

func TestDay2P1(t *testing.T) {
	t1 := "roygbv"
	t2 := "vbgyor"
	t3 := "vvvvvv"

	d := calcDistance(t1)
	if d != 11 {
		t.Errorf("Test 1 Expected 11, calculated: %d", d)
	}

	d = calcDistance(t2)
	if d != 30 {
		t.Errorf("Test 2 Expected 30, calculated: %d", d)
	}

	d = calcDistance(t3)
	if d != 35 {
		t.Errorf("Test 3 Expected 35, calculated: %d", d)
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
