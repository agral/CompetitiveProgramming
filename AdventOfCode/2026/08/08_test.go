package AoC2608

import "testing"

func Test_parts(t *testing.T) {
	testcases := []struct {
		inputFile string
		expectedA string
		expectedB string
	}{
		{"AoC2608_example.txt", "dceacbed", "edebcaac"},
		{"AoC2608_input.txt", "gral", "gral"},
	}

	for _, tc := range testcases {
		actualA := partA(tc.inputFile)
		if actualA != tc.expectedA {
			t.Errorf("Testcase partA (%s) failed: want %q, got %q",
				tc.inputFile, tc.expectedA, actualA)
		}
		actualB := partB(tc.inputFile)
		if actualB != tc.expectedB {
			t.Errorf("Testcase partB (%s) failed: want %q, got %q",
				tc.inputFile, tc.expectedB, actualB)
		}
	}
}
