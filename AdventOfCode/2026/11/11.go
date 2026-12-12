package AoC2611

import (
	"AoC/utils"
	"fmt"
	"strconv"
	"strings"
)

func partA(inputFile string) int {
	input := utils.GetContents(inputFile)
	acc := 2026
	for _, raw := range input {
		// Example: acc = 2109 - acc if acc > 1055
		// 1. skip past the `acc = ` part, it's always the same.
		raw = raw[6:]

		// 2. Can this instruction be executed? Assume "yes",
		canRun := true

		// but if there is an " if " token present in the end:
		if strings.Contains(raw, " if ") {
			// if so, then split around the "if" part:
			parts := strings.Split(raw, " if ")
			// rewrite the instruction without a conditional back to `raw`,
			raw = parts[0]
			// then parts[1] is either "acc > X" or "acc < X".
			// Check which one it is,
			cond := strings.Split(parts[1], " ")
			number, _ := strconv.Atoi(cond[2])
			// and finally verify that this instruction can be executed.
			// it only can not if the conditional is not held.
			if (cond[1] == "<" && acc >= number) || (cond[1] == ">" && acc <= number) {
				canRun = false
			}
		}

		// 3. Execute the instruction, if it can be executed --
		// by virtue of either the conditional holding, or there being no conditional at all.
		if canRun {
			parts := strings.Split(raw, " ")
			if parts[1] == "+" {
				number, _ := strconv.Atoi(parts[2])
				acc += number
			} else if parts[1] == "-" {
				number, _ := strconv.Atoi(parts[0])
				acc = number - acc
			}
		}
		fmt.Printf("acc=%d\n", acc)
	}

	return acc
}

func partB(inputFile string) int {
	//input := utils.GetContents(inputFile)
	//fmt.Println(input[0])

	return -1
}
