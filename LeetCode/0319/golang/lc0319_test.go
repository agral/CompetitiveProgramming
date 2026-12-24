package lc0319

import "testing"

func Test_bulbSwitch(t *testing.T) {
	testcases := []struct {
		n        int
		expected int
	}{
		{3, 1},
		{0, 0},
		{1, 1},
		{8, 2},
		{9, 3},
		{10, 3},
		{15, 3},
		{16, 4},
	}

	for i, tc := range testcases {
		actual := bulbSwitch(tc.n)
		if actual != tc.expected {
			t.Errorf("Testcase bulbSwitch#%02d (%v) failed: want %d, got %d",
				i+1, tc.n, tc.expected, actual)
		}
		actual = bulbSwitchCountup(tc.n)
		if actual != tc.expected {
			t.Errorf("Testcase bulbSwitchCountup#%02d (%v) failed: want %d, got %d",
				i+1, tc.n, tc.expected, actual)
		}
	}
}
