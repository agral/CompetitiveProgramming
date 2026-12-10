package lc2295

import (
	"slices"
	"testing"
)

func Test_arrayChange(t *testing.T) {
	testcases := []struct {
		nums       []int
		operations [][]int
		expected   []int
	}{
		{
			[]int{1, 2, 4, 6},
			[][]int{{1, 3}, {4, 7}, {6, 1}},
			[]int{3, 2, 7, 1},
		},
		{
			[]int{1, 2},
			[][]int{{1, 3}, {2, 1}, {3, 2}},
			[]int{2, 1},
		},
	}

	for i, tc := range testcases {
		actual := arrayChange(tc.nums, tc.operations)
		if !slices.Equal(actual, tc.expected) {
			t.Errorf("Testcase arrayChange#%02d (%v) failed: want %v, got %v",
				i+1, tc.nums, tc.expected, actual)
		}
	}
}
