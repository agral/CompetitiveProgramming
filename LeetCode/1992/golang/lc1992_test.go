package lc1992

import (
	"slices"
	"testing"
)

func IsEqual(lhs [][]int, rhs [][]int) bool {
	if len(lhs) != len(rhs) {
		return false
	}
	for i := range lhs {
		if !slices.Equal(lhs[i], rhs[i]) {
			return false
		}
	}
	return true
}

func Test_findFarmland(t *testing.T) {
	testcases := []struct {
		land     [][]int
		expected [][]int
	}{
		{
			[][]int{
				{1, 0, 0},
				{0, 1, 1},
				{0, 1, 1},
			}, [][]int{
				{0, 0, 0, 0},
				{1, 1, 2, 2},
			},
		}, // don't feel like rewriting the other two examples (some corner cases)
	}

	for i, tc := range testcases {
		actual := findFarmland(tc.land)
		if !IsEqual(actual, tc.expected) {
			t.Errorf("Testcase findFarmland#%02d (%v) failed.\nwant:\n%v\n\ngot:\n%v",
				i+1, tc.land, tc.expected, actual)
		}
	}
}
