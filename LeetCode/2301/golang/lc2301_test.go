package lc2301

import "testing"

func Test_matchReplacement(t *testing.T) {
	testcases := []struct {
		s        string
		sub      string
		mappings [][]byte
		expected bool
	}{
		{"fool3e7bar", "leet", [][]byte{{'e', '3'}, {'t', '7'}, {'t', '8'}}, true},
		{"fooleetbar", "f00l", [][]byte{{'o', '0'}}, false},
		{"Fool33tbaR", "leetd", [][]byte{{'e', '3'}, {'t', '7'}, {'t', '8'}, {'d', 'b'}, {'p', 'b'}}, true},
	}

	for i, tc := range testcases {
		actual := matchReplacement(tc.s, tc.sub, tc.mappings)
		if actual != tc.expected {
			t.Errorf("Testcase matchReplacement#%02d (%v | %v) failed: want %t, got %t",
				i+1, tc.s, tc.sub, tc.expected, actual)
		}
	}
}
