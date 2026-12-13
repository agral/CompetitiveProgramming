package AoC2606

import (
	"AoC/utils"
	"maps"
	"slices"
	"strconv"
	"strings"
)

// Runtime complexity: O(len(connections)) == O(n)
// Auxiliary space: O(len(connections)) == O(n)
// Subjective level: medium
// Solved on: 2026-12-06
func partA(inputFile string) int {
	manual := utils.GetContents(inputFile)
	connections := make(map[int][]int)
	for _, line := range manual {
		parts := strings.Split(line, "-")
		origin, _ := strconv.Atoi(parts[0])
		for t := range strings.SplitSeq(parts[1], ",") {
			target, _ := strconv.Atoi(t)
			connections[origin] = append(connections[origin], target)
			connections[target] = append(connections[target], origin)
		}
	}

	// Approach: Remove the border parts (three connections) and the four corner parts (two connections).
	// Repeat this skinning of the onion until only one element remains. This is the central part.
	for len(connections) > 1 {
		frontier := []int{}
		for id, conn := range connections {
			if len(conn) == 2 || len(conn) == 3 {
				frontier = append(frontier, id)
			}
		}
		// Remove all the mentions of the frontier items from all the map elements.
		// This effectively removes them.
		for _, removedId := range frontier {
			delete(connections, removedId)
			for id := range connections {
				connections[id] = slices.DeleteFunc(connections[id], func(value int) bool {
					return value == removedId
				})
			}
		}
	}
	k := slices.Collect(maps.Keys(connections))
	return k[0]
}
