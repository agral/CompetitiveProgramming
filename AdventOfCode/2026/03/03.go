package AoC2603

// Runtime complexity: O(n^3)
// Auxiliary space: O(1)
// Subjective level: medium-
// Solved on: 2026-12-03
func partA(forest []string) int {
	L := len(forest) // H == W guaranteed.
	numSquares := 0
	for by := 0; by < L; by++ {
		for bx := 0; bx < L; bx++ {
			if forest[by][bx] == '#' {
				maxSize := L - 1 - max(by, bx)
				for s := 1; s <= maxSize; s++ {
					if forest[by+s][bx] == '#' && forest[by][bx+s] == '#' && forest[by+s][bx+s] == '#' {
						numSquares++
						//fmt.Printf("Square: (%d, %d), size %d\n", by, bx, s)
					}
				}
			}
		}
	}
	return numSquares
}
