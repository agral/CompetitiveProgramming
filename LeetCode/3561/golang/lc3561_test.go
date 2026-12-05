package lc3561

import "testing"

func Test_resultingString(t *testing.T) {
	testcases := []struct {
		s        string
		expected string
	}{
		{"abc", "c"},
		{"adcb", ""},
		{"zadb", "db"},
	}

	for i, tc := range testcases {
		actual := resultingString(tc.s)
		if actual != tc.expected {
			t.Errorf("Testcase resultingString#%02d (%s) failed: want %s, got %s",
				i+1, tc.s, tc.expected, actual)
		}
	}
}
