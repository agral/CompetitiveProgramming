package lc2086

import "testing"

func Test_minimumBuckets(t *testing.T) {
	testcases := []struct {
		hamsters string
		expected int
	}{
		{"H..H", 2},
		{".H.H.", 1},
		{".HHH.", -1},
		{"H", -1},
		{"HH.", -1},
		{"H.HH", -1},
		{"H.H.H.H", 2},
		{"H.HH.H", 2},
		{"H.H.H.H.H", 3},
	}

	for i, tc := range testcases {
		actual := minimumBuckets(tc.hamsters)
		if actual != tc.expected {
			t.Errorf("Testcase minimumBuckets#%02d (%v) failed: want %d, got %d",
				i+1, tc.hamsters, tc.expected, actual)
		}
	}
}
