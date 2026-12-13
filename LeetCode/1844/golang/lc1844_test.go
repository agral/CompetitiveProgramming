package lc1844

import "testing"

func Test_replaceDigits(t *testing.T) {
	testcases := []struct {
		s        string
		expected string
	}{
		{"a1c1e1", "abcdef"},
		{"a1b2c3d4e", "abbdcfdhe"},
	}

	for i, tc := range testcases {
		actual := replaceDigits(tc.s)
		if actual != tc.expected {
			t.Errorf("Testcase replaceDigits#%02d (%q) failed: want %q, got %q",
				i+1, tc.s, tc.expected, actual)
		}
	}
}
