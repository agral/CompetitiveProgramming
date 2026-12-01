package lc1201

// Runtime complexity: O(log(n)) (in theory.)
// Aux space: O(1)
func gcd(a int64, b int64) int64 {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

// Runtime complexity: O(log(n)).
// - calls gcd 4 times, so O(log(n))
// - then performs a binary search between 1 and 2e9 (also O(n)).
// - all the other operations are O(1).

// Auxiliary space: O(1)
// Subjective level: medium+, had to work this one out
// (the formula - I remember using it in high school when prepping for the olympiad).
// Solved on: 2026-12-01
func nthUglyNumber(n int, a int, b int, c int) int {
	n64, a64, b64, c64 := int64(n), int64(a), int64(b), int64(c)
	ab := a64 * b64 / gcd(a64, b64)
	bc := b64 * c64 / gcd(b64, c64)
	ac := a64 * c64 / gcd(a64, c64)
	abc := ab * c64 / gcd(ab, c64)

	// Perform a binary search:
	low, high := int64(1), int64(2_000_000_000)
	for low < high {
		mid := (low + high) / 2 // int64, won't overflow.
		if mid/a64+mid/b64+mid/c64-mid/ab-mid/bc-mid/ac+mid/abc >= n64 {
			high = mid
		} else {
			low = mid + 1
		}
	}
	return int(low)
}
