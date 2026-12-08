package lc2256

import "testing"

func Test_minimumAverageDifference(t *testing.T) {
	testcases := []struct {
		nums     []int
		expected int
	}{
		{[]int{2, 5, 3, 9, 5, 3}, 3},
		{[]int{0}, 0},
		{[]int{71826576}, 0},
		{[]int{1, 2, 3}, 0},
		{[]int{1, 103, 1, 101}, 1},
		{[]int{1, 103, 1, 1, 101, 1}, 2},
		{[]int{0, 0, 0, 0, 0, 9, 0, 0, 0}, 0}, // all have same diff, must return 0.
		{[]int{0, 9, 0, 0, 0, 0, 0, 0, 9}, 3}, // remember that it's an average, not a sum. Return 3, not 1.

		// A tricky case. At index 5, avgLeft=9/6 == 1; avgRight=9/3 == 3, diff is 2.
		// But it's the same diff as at idx 0: 18/8 == 2 (rounded down); diff is 2 too.
		// So 0 is the answer, even though the array is seemingly split evenly at idx 5.
		{[]int{0, 0, 0, 0, 0, 9, 9, 0, 0}, 0},
	}

	for i, tc := range testcases {
		actual := minimumAverageDifference(tc.nums)
		if actual != tc.expected {
			t.Errorf("Testcase minimumAverageDifference#%02d (%v) failed: want %d, got %d",
				i+1, tc.nums, tc.expected, actual)
		}
	}
}
