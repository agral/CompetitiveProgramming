package lc1961

import "testing"

func Test_isPrefixString(t *testing.T) {
	testcases := []struct {
		s        string
		words    []string
		expected bool
	}{
		{"iloveleetcode", []string{"i", "love", "leetcode", "apples"}, true},
		{"iloveleetcode", []string{"apples", "i", "love", "leetcode"}, false},
		{"iloveleetcode", []string{"i", "love", "leet", "codetoo"}, false},
		{"iloveleetcode", []string{"i", "love"}, false},
		{"ilovelee", []string{"i", "love", "leetcode"}, false},
	}

	for i, tc := range testcases {
		actual := isPrefixString(tc.s, tc.words)
		if actual != tc.expected {
			t.Errorf("Testcase isPrefixString#%02d (%s, words=%v) failed: want %t, got %t",
				i+1, tc.s, tc.words, tc.expected, actual)
		}
	}
}
