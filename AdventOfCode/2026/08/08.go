package AoC2608

import (
	"AoC/utils"
	"math"
	"strconv"
	"strings"
)

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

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
	sw := GetSeedword(inputFile)
	sw.Start += 100_000_000_000_000 // OK, I'm a bit short of being able to spare a 100T of memory for a string.

	// the anticrypto password is generated such that its length is the sum
	// of original seed's length + (1+2+3+...+n. == n(n+1)/2)
	// So for length 100T, I'd need many rounds:
	// rounds = \ceil{(\sqrt{8*i - (len(seed)-1)}+1) / 2}.
	// So, a recursive function to calculate the actual value of the ith letter of the anticrypto password:
	L := len(sw.Seed)
	var getIndexInSeed func(idx int) int
	getIndexInSeed = func(idx int) int {
		stepNo := int(math.Ceil((math.Sqrt(float64(8*(idx-L+1)+1)) - 1) / 2))
		resultingIndex := stepNo + abs(idx-(int(stepNo*(stepNo+1)/2)+L-1)) - 1
		if resultingIndex >= L { // recurse until index is in range of seed's length (-1, we're 0-indexing)
			return getIndexInSeed(resultingIndex)
		}
		return resultingIndex
	}

	ans := make([]byte, sw.Length)
	for idx := range sw.Length {
		seedIdx := getIndexInSeed(sw.Start + idx - 1)
		ans[idx] = sw.Seed[seedIdx]
	}

	return string(ans)
}
