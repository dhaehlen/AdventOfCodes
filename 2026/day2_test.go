package main

import "testing"

func TestDay2(t *testing.T) {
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
