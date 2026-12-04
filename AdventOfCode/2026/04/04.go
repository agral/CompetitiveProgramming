package AoC2601

import (
	"AoC/utils"
	"fmt"
	"math"
	"strings"
)

// Don't use 0-5 for colors. Then one could not tell the difference
// between seeds "rro" and "ro" (both evaluate to 001/01 == 1).
// With 1-6 for valid indices, "rro" is 112, and ro is 12; 112 != 12.
var COLORS = [7]rune{'!', 'r', 'o', 'y', 'g', 'b', 'v'}
var COLOR_TO_INT = map[rune]int{
	'r': 1,
	'o': 2,
	'y': 3,
	'g': 4,
	'b': 5,
	'v': 6,
}

// Generates the next valid seed.
// A valid seed is a number consisting of digits 1 to 6 inclusively.
func next(num int) int {
	// Just add "1" to the num. But careful, the digits are shifted!
	L := int(math.Log10(float64(num))) + 1
	carry := 1 // reuse the carry flag to add the initial "1".
	ans := 0

	for index := range L {
		d := (num % 10) + carry
		carry = 0
		if d == 7 {
			d = 1
			carry = 1
		}
		ans += int(math.Pow10(index)) * d
		num /= 10
	}
	// If there's still a carry, extend:
	if carry > 0 {
		ans += int(math.Pow10(L)) * 1
	}

	return ans
}

func matches(seed string, barcode string) bool {
	L := len(seed)
	for i, ch := range barcode {
		if ch != '?' { // '?' matches anything, so just continue.
			if seed[i%L] != barcode[i] {
				return false
			}
		}
	}
	return true
}

func matchesI(seed int, barcode string) bool {
	// convert an int-seed to a string-seed, then check whether these match.
	L := int(math.Log10(float64(seed))) + 1 // don't need to take care of border cases.
	s := make([]rune, L)
	for l := L - 1; l >= 0; l-- {
		digit := seed % 10
		s[l] = COLORS[digit]
		seed /= 10
	}
	return matches(string(s), barcode)
}

// Runtime complexity: O(k*(6^n)), luckily the barcodes are not that long (up to ~8 chars).
// Auxiliary space: O(1)
// Subjective level: medium
// Solved on: 2026-12-02
func partA(inputFile string) int {
	// Get the barcodes from the input file.
	barcodes := utils.GetContents(inputFile)

	total := 0 // the total count of all the instructions sent to the barcode printer
	for _, barcode := range barcodes {
		seed := 1
		for !matchesI(seed, barcode) {
			seed = next(seed)
		}
		//fmt.Printf("Matched seed %d to barcode %s\n", seed, barcode)
		total += 1 + int(math.Log10(float64(seed))) // add the length (the count of digits) of seed to total.
	}

	return total
}

func canReprint(seedLen int, barcode string) bool {
	seed := make([]rune, seedLen)
	for k := range seedLen {
		seed[k] = '*' // initially, any character can go into seed's kth position, denoted by *
	}

	for i, ch := range barcode {
		if ch != '?' {
			s := i % seedLen
			if seed[s] == '*' {
				seed[s] = ch
			} else if seed[s] != ch {
				return false
			}
		}
	}

	return true
}

// Runtime complexity: O(n^2)
// Auxiliary space: O(n)
// Subjective level: medium-; this is actually much easier than my generator approach from Part A
// (but hey, I really like custom generators and treating strings as numbers...)
// Solved on: 2026-12-02
func partB(inputFile string) int {
	// To quote myself from partA: luckily the barcodes are not that long (up to ~8 chars).
	// Well, now they are, and I won't be able to gen-them-all anymore.
	// Approach: try recreating the seed of increasing length until one fits.

	barcodes := utils.GetContents(inputFile)
	// Make a single long barcode:
	var sb strings.Builder
	for _, barcode := range barcodes {
		sb.WriteString(barcode)
	}
	barcode := sb.String()

	for l := 1; l < len(barcode); l++ { // could go with binary search, but can't be bothered.
		if canReprint(l, barcode) {
			fmt.Println("Can reprint with", l)
			return l
		}
	}

	return -71826576
}
