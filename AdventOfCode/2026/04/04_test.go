package AoC2601

import "testing"

func Test_next(t *testing.T) {
	testcases := []struct {
		num  int
		next int
	}{
		{1, 2},
		{111, 112},
		{6, 11},
		{61, 62},
		{65, 66},
		{66, 111},
		{66666, 111111},
		{66366, 66411},
		{123456, 123461},
	}
	for _, tc := range testcases {
		result := next(tc.num)
		if result != tc.next {
			t.Errorf("Testcase next(%d) failed: want %d, got %d",
				tc.num, tc.next, result)
		}
	}
}

func Test_matches(t *testing.T) {
	testcases := []struct {
		seed       string
		barcode    string
		isMatching bool
	}{
		{"rgbrgbrgbr", "rgbrgbrgbr", true},
		{"rgb", "rgbrgbrgbr", true},
		{"bgr", "rgbrgbrgbr", false},
		{"orv", "?rv", true},
		{"vrv", "?rv", true},
		{"vr", "?rv", true},
		{"rv", "?rv", false},
		{"ovyvo", "o??v???y", true},
		{"oyyvy", "o??v???y", true},
		{"ovyv", "o??v???y", false},
		{"vvbg", "??bg?v??", true},
		{"vvbv", "??bg?v??", false},
		{"b", "??b?????", true},
		{"g", "??b?????", false},
		{"b", "???", true},
		{"g", "???", true},
	}

	for _, tc := range testcases {
		result := matches(tc.seed, tc.barcode)
		if result != tc.isMatching {
			t.Errorf("Testcase matches(seed=%s, barcode=%s) failed: want %t, got %t",
				tc.seed, tc.barcode, tc.isMatching, result)
		}
	}
}

func Test_matchesI(t *testing.T) {
	testcases := []struct {
		seedI      int
		barcode    string
		isMatching bool
	}{
		{1451451451, "rgbrgbrgbr", true},
		{145, "rgbrgbrgbr", true},
		{541, "rgbrgbrgbr", false},
		{216, "?rv", true},
		{616, "?rv", true},
		{61, "?rv", true},
		{16, "?rv", false},
		{26362, "o??v???y", true},
		{23363, "o??v???y", true},
		{2636, "o??v???y", false},
		{6654, "??bg?v??", true},
		{6656, "??bg?v??", false},
		{5, "??b?????", true},
		{4, "??b?????", false},
		{5, "???", true},
		{4, "???", true},
	}

	for _, tc := range testcases {
		result := matchesI(tc.seedI, tc.barcode)
		if result != tc.isMatching {
			t.Errorf("Testcase matchesI(seed=%d, barcode=%s) failed: want %t, got %t",
				tc.seedI, tc.barcode, tc.isMatching, result)
		}
	}

}

func Test_partA(t *testing.T) {
	testcases := []struct {
		input_file string
		expectedA  int
	}{
		{"AoC2604_example.txt", 16},
		{"AoC2604_input.txt", 7893},
	}

	for _, tc := range testcases {
		actualA := partA(tc.input_file)
		if actualA != tc.expectedA {
			t.Errorf("Testcase partA (%v) failed: want %d, got %d",
				tc.input_file, tc.expectedA, actualA)
		}
	}
}

func Test_partB(t *testing.T) {
	testcases := []struct {
		input_file string
		expectedB  int
	}{
		{"AoC2604_exampleB.txt", 16},
		{"AoC2604_input.txt", 1995},
	}

	for _, tc := range testcases {
		actualB := partB(tc.input_file)
		if actualB != tc.expectedB {
			t.Errorf("Testcase partB (%v) failed: want %d, got %d",
				tc.input_file, tc.expectedB, actualB)
		}
	}
}
