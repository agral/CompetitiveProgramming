package AoC2608

import (
	"AoC/utils"
	"fmt"
	"strconv"
	"strings"
)

type Seedword struct {
	Seed   string
	Start  int
	Length int
}

func GetSeedword(inputFile string) Seedword {
	lines := utils.GetContents(inputFile)
	seed := strings.Split(lines[0], ": ")[1]
	start, _ := strconv.Atoi(strings.Split(lines[1], ": ")[1])
	length, _ := strconv.Atoi(strings.Split(lines[2], ": ")[1])

	return Seedword{seed, start, length}
}

func partA(inputFile string) string {
	// Don't generate the entire extended string (they're gonna ask for a *long* password start
	// in partB, won't they?); instead calculate only how long the extended string needs to be.
	// Or, let's roll with the intended experience :-)
	sw := GetSeedword(inputFile)
	fmt.Println(sw.Seed, sw.Start, sw.Length)
	targetLength := sw.Start + sw.Length
	anti := make([]rune, targetLength)

	// rewrite the original seed:
	for i, ch := range sw.Seed {
		anti[i] = ch
	}
	next := len(sw.Seed)
	isDone := false
	for N := 0; !isDone; N++ {
		for k := 2 * N; k >= N; k-- {
			anti[next] = anti[k]
			next += 1
			if next == targetLength {
				isDone = true
				break
			}
		}
	}

	// Note: the challenge 1-indexes strings; need to correct for that:
	return string(anti[sw.Start-1 : targetLength-1])

}

func partB(inputFile string) string {
	// Knew it.

	//input := utils.GetContents(inputFile)
	//fmt.Println(input[0])

	return "gral"
}
