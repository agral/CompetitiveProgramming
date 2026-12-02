package AoC2602

import "strings"

// Runtime complexity: O(n)
// Auxiliary space: O(36) == O(1)
// Subjective level: easy
// Solved on: 2026-12-02
func partA(program string) int {
	// ROYGBV
	colorToIndex := map[byte]int{'r': 0, 'o': 1, 'y': 2, 'g': 3, 'b': 4, 'v': 5}

	total := 0 // the total distance traveled
	curr := 0  // the robot is currently standing on a RED waypoint

	// dist[current][destination] holds the minimum distance to travel from current waypoint to target waypoint.
	dist := make([][]int, 6)
	for c := range 6 {
		dist[c] = make([]int, 6)
		for d := range 6 {
			dist[c][d] = d + 6 - c // could use mod 6, but then have to handle 0 specially. So let's stick with this.
			if d-c >= 1 {
				dist[c][d] = d - c
			} else {
				dist[c][d] = 6 + d - c
			}
		}
	}

	for i := range program {
		target := colorToIndex[program[i]]
		total += dist[curr][target]
		curr = target
	}

	return total
}

// Runtime complexity: O(n)
// Auxiliary space: O(n)
// Subjective level: easy+
// Solved on: 2026-12-02
func partB(program string) int {
	colorToIndex := map[byte]int{'r': 0, 'o': 1, 'y': 2, 'g': 3, 'b': 4, 'v': 5}

	// Sort the program so that it goes R->V->B->G->Y->O.
	occ := make([]int, 6)
	for i := range program {
		occ[colorToIndex[program[i]]] += 1
	}

	sb := strings.Builder{} // i'm so lazy today
	for r := 0; r < occ[0]; r++ {
		sb.WriteByte('r')
	}
	for i := 5; i >= 1; i-- {
		letter := "roygbv"[i]
		for range occ[i] {
			sb.WriteByte(letter)
		}
	}

	newProgram := sb.String()
	return partA(newProgram)
}
