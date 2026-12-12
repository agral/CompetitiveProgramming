package lc3732

import "testing"

func Test_maxProduct(t *testing.T) {
	testcases := []struct {
		nums     []int
		expected int64
	}{
		{[]int{-5, 7, 0}, int64(3_500_000)},
		{[]int{-4, -2, -1, -3}, int64(1_200_000)},
		{[]int{0, 10, 0}, int64(0)},
	}

	for i, tc := range testcases {
		actual := maxProduct(tc.nums)
		if actual != tc.expected {
			t.Errorf("Testcase maxProduct#%02d (%v) failed: want %d, got %d",
				i+1, tc.nums, tc.expected, actual)
		}
	}
}
