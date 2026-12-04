package lc3884

import "testing"

func Test_firstMatchingIndex(t *testing.T) {
	testcases := []struct {
		s        string
		expected int
	}{
		{"abcacbd", 1},
		{"abc", 1},
		{"abcdab", -1},
	}

	for i, tc := range testcases {
		actual := firstMatchingIndex(tc.s)
		if actual != tc.expected {
			t.Errorf("Testcase firstMatchingIndex#%02d (%v) failed: want %d, got %d",
				i+1, tc.s, tc.expected, actual)
		}
	}
}
