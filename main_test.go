package main

import "testing"

func TestGenerateRandomElementsValid(t *testing.T) {
	size := 1000
	elements := generateRandomElements(size)

	if len(elements) != size {
		t.Errorf("Expected length %d, got %d", size, len(elements))
	}
}

func TestGenerateRandomElementsZero(t *testing.T) {
	size := 0
	elements := generateRandomElements(size)

	if elements != nil {
		t.Errorf("Expected nil for size 0, got slice of length %d", len(elements))
	}
}

func TestGenerateRandomElementsNegative(t *testing.T) {
	size := -1000
	elements := generateRandomElements(size)

	if elements != nil {
		t.Errorf("Expected nil for negative size, got slice of length %d", len(elements))
	}
}

func TestMaximum(t *testing.T) {
	testCases := [][]int{
		{1, 5, 3, 9, 2},
		{-5, -2, -8, -1},
		{100},
		{},
		{1, 2, 3, 4, 5},
	}
	expected := []int{9, -1, 100, 0, 5}

	for i, test := range testCases {
		result := maximum(test)
		if result != expected[i] {
			t.Errorf("Test case %d: maximum(%v) = %d; expected %d",
				i, test, result, expected[i])
		}
	}
}
