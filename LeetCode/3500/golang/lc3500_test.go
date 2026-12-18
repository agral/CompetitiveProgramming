package lc3500

import "testing"

func Test_minimumCost(t *testing.T) {
	testcases := []struct {
		nums     []int
		cost     []int
		k        int
		expected int64
	}{
		{[]int{3, 1, 4}, []int{4, 6, 6}, 1, 110},
		{
			[]int{4, 8, 5, 1, 14, 2, 2, 12, 1},
			[]int{7, 2, 8, 4, 2, 2, 1, 1, 2},
			7,
			985,
		},
	}

	for i, tc := range testcases {
		actual := minimumCost(tc.nums, tc.cost, tc.k)
		if actual != tc.expected {
			t.Errorf("Testcase minimumCost#%02d (nums=%v, cost=%v, k=%d) failed: want %d, got %d",
				i+1, tc.nums, tc.cost, tc.k, tc.expected, actual)
		}
	}
}
