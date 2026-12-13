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

// Runtime complexity: O(n^4)
// Auxiliary space: O(1)
// Subjective level: medium
// Solved on: 2026-12-13
func partB(forest []string) int {
	L := len(forest) // H == W guaranteed again.
	numSquares := 0

	for by := 0; by < L; by++ {
		for bx := 0; bx < L; bx++ {
			if forest[by][bx] == '#' {
				// Now: for each tree in the quarter to the right-down of this tree;
				// including the rightwards (horizontal) border, but not including the bottom (vertical) border
				// (so that we don't double-count the squares!),
				// these two trees may form a side of a square. So,
				for sy := by; sy < L; sy++ {
					for sx := bx + 1; sx < L; sx++ {
						// 1. Assuming (by, bx) a base point and (sy, sx) a second point
						// of the possible square (both are trees):
						if forest[sy][sx] == '#' {
							// 2. Points (by,bx) and (sy,sx) form the "top" side of the square.
							// the top side is built using the following offsets from base point:
							deltaY, deltaX := sy-by, sx-bx

							// 3. But! It's rotated 90* from the "top" side. So, the rotated
							// deltas become: we're adding dx at "y" coord, and we're
							// SUBTRACTING dy at "x" coord. Let's just define the "rotated" delta:
							ry, rx := deltaX, -deltaY

							// 4. So now if the points at offsets [ry,rx] from the two points
							// defined above are also trees, we've just found a square.
							// First check if these are still in bounds of the forest:
							ty, tx := by+ry, bx+rx // the third point
							fy, fx := sy+ry, sx+rx // the fourth point
							if ty < L && tx >= 0 && fy < L && fx >= 0 {
								//fmt.Println(ty, tx, fy, fx)
								// 5. And if these are still in bounds of the forest,
								// check if (ty,tx) and (fy,fx) contain trees. If yes -- that's a square.
								if forest[ty][tx] == '#' && forest[fy][fx] == '#' {
									numSquares += 1
								}
							}
						}
					}
				}
			}
		}
	}
	return numSquares
}
