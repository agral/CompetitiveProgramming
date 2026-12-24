package lc0319

import "math"

// Runtime complexity: O(sqrt(n))
// Auxiliary space: O(1)
// Subjective level: medium-
// Solved on: 2026-12-24
func bulbSwitchCountup(n int) int {
	// the bulbs are initially off, and then get flipped on each round whose number
	// is an even divider of the bulb's index. So e.g. lightbulb #10 gets flipped
	// on rounds: 1, 2, 5, and 10. The only lightbulbs that remain ON in the end
	// are those that have an odd number of factors. And the only numbers that
	// have odd number of factors are square numbers - for example, lightbulb #9
	// (== 3*3) gets flipped on rounds 1, 3, 9; and remains on in the end.
	// So, the total count of lightbulbs that are on after n rounds
	// is the total count of square numbers <= n.
	ans := 0
	for i := 1; i*i <= n; i++ {
		ans += 1
	}
	return ans
}

// Wait, it can (can it?) be done in O(1) too:

// Runtime complexity: O(1)
// Auxiliary space: O(1)
// Subjective level: medium-
// Solved on: 2026-12-24
func bulbSwitch(n int) int {
	// the bulbs are initially off, and then get flipped on each round whose number
	// is an even divider of the bulb's index. So e.g. lightbulb #10 gets flipped
	// on rounds: 1, 2, 5, and 10. The only lightbulbs that remain ON in the end
	// are those that have an odd number of factors. And the only numbers that
	// have odd number of factors are square numbers - for example, lightbulb #9
	// (== 3*3) gets flipped on rounds 1, 3, 9; and remains on in the end.
	// So, the total count of lightbulbs that are on after n rounds
	// is the total count of square numbers <= n.
	count_of_square_numbers_upto_and_including_n := int(math.Sqrt(float64(n)))
	return count_of_square_numbers_upto_and_including_n
}
