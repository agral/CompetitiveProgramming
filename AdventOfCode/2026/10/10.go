package AoC2610

import (
	"AoC/utils"
	"fmt"
)

type Lab struct { // lab is short for a labyrinth, of course.
	H int
	W int
	m [][]byte // a map of the lab
}

func (l *Lab) Print() {
	for h := range l.H {
		fmt.Println(string(l.m[h]))
	}
	fmt.Println()
}

func (l *Lab) FindExit(h int, w int) int {
	// Flood-fill the laboratory from the starting tile. Whichever tile reaches
	// the exit first is the shortest path.
	thisFlood := [][2]int{{h, w}}
	nextFlood := [][2]int{}
	l.m[h][w] = '.'                   // mark the starting square as walkable tile (was: a robot).
	for numSteps := range 1_000_000 { // exits are reachable, *find* them.
		for _, cell := range thisFlood {
			// Check if this point is an exit. If so, hooray - return the total number of steps made.
			y, x := cell[0], cell[1]
			if l.m[y][x] == 'S' {
				return numSteps
			} else if l.m[y][x] == '.' {
				// walk in every walkable, not-yet-walked direction:
				if l.m[y-1][x] == '.' || l.m[y-1][x] == 'S' {
					nextFlood = append(nextFlood, [2]int{y - 1, x})
				}
				if l.m[y+1][x] == '.' || l.m[y+1][x] == 'S' {
					nextFlood = append(nextFlood, [2]int{y + 1, x})
				}
				if l.m[y][x-1] == '.' || l.m[y][x-1] == 'S' {
					nextFlood = append(nextFlood, [2]int{y, x - 1})
				}
				if l.m[y][x+1] == '.' || l.m[y][x+1] == 'S' {
					nextFlood = append(nextFlood, [2]int{y, x + 1})
				}
			}

			// mark this step as visited, so that it won't be regarded again in the next iterations.
			l.m[y][x] = 'x'
		}
		// After the entire flood (ith step) has been processed, flip the flood slices:
		thisFlood = nextFlood[:]
		nextFlood = make([][2]int, 0)
	}

	return -1
}

func (l *Lab) GetExitScore() int {
	score := 0
	for h := range l.H {
		for w := range l.W {
			if l.m[h][w] == '@' {
				score += l.FindExit(h, w)
			}
		}
	}
	return score
}

func ReadLabs(inputFile string) []Lab {
	input := utils.GetContents(inputFile)
	labs := []Lab{}
	labmap := [][]byte{}

	for _, line := range input {
		if len(line) == 0 { // for empty lines, append the map just processed to the list of labs.
			h, w := len(labmap), len(labmap[0])
			labs = append(labs, Lab{h, w, labmap})
			labmap = [][]byte{}
		} else {
			// append this nonempty line to the map of the current labyrinth
			labmap = append(labmap, []byte(line))
		}
	}
	// after the file is parsed, add the last lab (there's no terminating empty line, and that's OK).
	labs = append(labs, Lab{len(labmap), len(labmap[0]), labmap})
	return labs
}

func partA(inputFile string) int {
	// Note: the robots are in separate rooms; there's no possibility of a robot
	// walking into another robot's path (for now, but maybe that'll change in part B?)
	labs := ReadLabs(inputFile)
	total := 1 // total holds the result of the multiplication of each individual lab's scores together.
	for _, lab := range labs {
		total *= lab.GetExitScore()
	}

	return total
}

func partB(inputFile string) int {
	//labs := ReadLabs(inputFile)
	total := 1

	return total
}
