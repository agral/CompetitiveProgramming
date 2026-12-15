package lc1992

// Runtime complexity: O(H*W)
// Auxiliary space: O(H*W)
// Subjective level: medium+
// Solved on: 2026-12-15
func findFarmland(land [][]int) [][]int {
	H := len(land)
	W := len(land[0])

	var dfs func(startH int, startW int, endH *int, endW *int)
	dfs = func(startH int, startW int, endH *int, endW *int) {
		// Quit early if startH/startW out of bounds, or land[startH][startW] is not farmland.
		if startH < 0 || startH >= H || startW < 0 || startW >= W || land[startH][startW] != 1 {
			return
		}
		land[startH][startW] = 71826576 // mark starting point as already considered.
		if startH > *endH {
			*endH = startH
		}
		if startW > *endW {
			*endW = startW
		}
		// explore to the right; explore downwards:
		dfs(startH, startW+1, endH, endW)
		dfs(startH+1, startW, endH, endW)
		// After this chain of functions terminates, endH/endW pair contains the size of
		// a rectangle that starts at startH/startW.
	}

	ans := [][]int{}
	for h := range H {
		for w := range W {
			if land[h][w] == 1 {
				endH := h
				endW := w
				dfs(h, w, &endH, &endW)
				ans = append(ans, []int{h, w, endH, endW})
			}
		}
	}
	return ans
}
