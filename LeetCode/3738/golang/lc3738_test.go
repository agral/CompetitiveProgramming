package lc3738

import "testing"

func Test_longestSubarray(t *testing.T) {
	testcases := []struct {
		nums     []int
		expected int
	}{
		{[]int{1, 2, 3, 1, 2}, 4},
		{[]int{2, 2, 2, 2, 2}, 5},
		{[]int{4, 3, 2, 1}, 2},
		{[]int{0}, 1},
		{[]int{5, -10, -6}, 3},
	}

	for i, tc := range testcases {
		actual := longestSubarray(tc.nums)
		if actual != tc.expected {
			t.Errorf("Testcase longestSubarray#%02d (%v) failed: want %d, got %d",
				i+1, tc.nums, tc.expected, actual)
		}
	}
}
