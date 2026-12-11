package lc3983

import "testing"

func Test_canMakeSubsequence(t *testing.T) {
	testcases := []struct {
		s        string
		t        string
		expected bool
	}{
		{"cat", "chat", true},
		{"apple", "berry", false},
		{"gh", "ahz", true},
		{"gh", "abcbg", false},
	}

	for i, tc := range testcases {
		actual := canMakeSubsequence(tc.s, tc.t)
		if actual != tc.expected {
			t.Errorf("Testcase canMakeSubsequence#%02d (s=%q, t=%q) failed: want %t, got %t",
				i+1, tc.s, tc.t, tc.expected, actual)
		}
	}
}
