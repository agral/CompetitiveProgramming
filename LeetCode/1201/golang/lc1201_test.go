package lc1201

import "testing"

func Test_nthUglyNumber(t *testing.T) {
	testcases := []struct {
		n        int
		a        int
		b        int
		c        int
		expected int
	}{
		{3, 2, 3, 5, 4},
		{4, 2, 3, 4, 6},
		{5, 2, 11, 13, 10},
	}

	for i, tc := range testcases {
		actual := nthUglyNumber(tc.n, tc.a, tc.b, tc.c)
		if actual != tc.expected {
			t.Errorf("Testcase nthUglyNumber#%02d (n=%d, a=%d, b=%d, c=%d) failed: want %d, got %d",
				i+1, tc.n, tc.a, tc.b, tc.c, tc.expected, actual)
		}
	}
}
