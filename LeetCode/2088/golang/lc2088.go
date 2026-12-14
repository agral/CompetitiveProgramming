package lc2088

import "slices"

// Runtime complexity: O(H*W)
// Auxiliary space: O(H*W)
// Subjective level: hard-
// note: tricky, yes. Harder than a medium+. But not "hard" hard.
// Solved on: 2026-12-14
func countPyramids(grid [][]int) int {
	H := len(grid)
	W := len(grid[0])

	process := func() int {
		// Prepare a deep-copy of the grid:
		dp := make([][]int, H)
		for h := range H {
			dp[h] = make([]int, W)
			copy(dp[h], grid[h])
		}
		// dp[h][w] will hold the maximum height of a pyramid of which (h,w) is the apex.

		total := 0
		for h := H - 2; h >= 0; h-- {
			for w := 1; w < W-1; w++ {
				if dp[h][w] == 1 { // only count once, and only proceed if this can indeed be a pyramid.
					// look at this trick: adds "1" to the height but only if the three squares
					// below form a pyramid base. If any is missing, min() returns 0, and the result stays 1.
					dp[h][w] = min(dp[h+1][w-1], dp[h+1][w], dp[h+1][w+1]) + 1

					total += (dp[h][w] - 1) // pyramids of height 1 should not be counted.
				}
			}
		}
		return total

	}

	// first count the "vanilla" pyramids (apex on the top),
	ans := process()

	// then count the "inverted" pyramids (apex on the bottom).
	slices.Reverse(grid)
	ans += process()

	return ans
}
