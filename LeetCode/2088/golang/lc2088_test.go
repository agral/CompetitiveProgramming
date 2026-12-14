package lc2088

import "testing"

func Test_countPyramids(t *testing.T) {
	testcases := []struct {
		grid     [][]int
		expected int
	}{
		{[][]int{
			{0, 1, 1, 0},
			{1, 1, 1, 1},
		}, 2},
		{[][]int{
			{1, 1, 1},
			{1, 1, 1},
		}, 2},
		{[][]int{
			{1, 1, 1, 1, 0},
			{1, 1, 1, 1, 1},
			{1, 1, 1, 1, 1},
			{0, 1, 0, 0, 1},
		}, 13},
	}

	for i, tc := range testcases {
		actual := countPyramids(tc.grid)
		if actual != tc.expected {
			t.Errorf("Testcase countPyramids#%02d (%v) failed: want %d, got %d",
				i+1, tc.grid, tc.expected, actual)
		}
	}
}
