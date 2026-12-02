package lc1202

import "testing"

func Test_smallestStringWithSwaps(t *testing.T) {
	testcases := []struct {
		s        string
		pairs    [][]int
		expected string
	}{
		//{"dcab", [][]int{{0, 3}, {1, 2}}, "bacd"},
		//{"dcab", [][]int{{0, 3}, {1, 2}, {0, 2}}, "abcd"},
		//{"cba", [][]int{{0, 1}, {1, 2}}, "abc"},
		{
			"tklkxyizmlqf",
			[][]int{{2, 10}, {3, 5}, {8, 11}, {1, 2}, {10, 6}, {4, 1}, {1, 10}, {5, 8}, {8, 3}, {10, 4}, {7, 3}, {10, 11}},
			"tfikklmqxlyz",
		},
	}

	for i, tc := range testcases {
		actual := smallestStringWithSwaps(tc.s, tc.pairs)
		if actual != tc.expected {
			t.Errorf("Testcase smallestStringWithSwaps#%02d (s=%s, pairs=%v) failed: want %s, got %s",
				i+1, tc.s, tc.pairs, tc.expected, actual)
		}
	}
}
