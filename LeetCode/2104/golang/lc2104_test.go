package lc2104

import "testing"

func Test_subArrayRanges(t *testing.T) {
	testcases := []struct {
		nums     []int
		expected int64
	}{
		{[]int{1, 2, 3}, int64(4)},
		{[]int{1, 3, 3}, int64(4)},
		{[]int{4, -2, -3, 4, 1}, int64(59)},
	}

	for i, tc := range testcases {
		actual := subArrayRanges(tc.nums)
		if actual != tc.expected {
			t.Errorf("Testcase subArrayRanges#%02d (%v) failed: want %d, got %d",
				i+1, tc.nums, tc.expected, actual)
		}
	}
}
