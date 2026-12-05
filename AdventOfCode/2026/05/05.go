package AoC2605

import (
	"AoC/utils"
	"fmt"
	"strconv"
	"strings"
)

type FancyKeyboard struct {
	LCD  int
	Keys []string
}

func (fk *FancyKeyboard) HandleKey(key string) {
	if key == "oct" { // convert to octal:
		octalValue, _ := strconv.Atoi(fmt.Sprintf("%o", fk.LCD))
		fk.LCD = octalValue
	} else if key == "bksp" {
		fk.LCD /= 10
	} else if key[0] == '*' {
		mulBy, _ := strconv.Atoi(key[1:])
		fk.LCD *= mulBy
	} else if key[0] == '/' {
		divBy, _ := strconv.Atoi(key[1:])
		fk.LCD /= divBy
	} else if strings.Contains(key, "->") {
		sides := strings.Split(key, "->")
		sLCD := strconv.Itoa(fk.LCD)
		replaced := strings.ReplaceAll(sLCD, sides[0], sides[1])
		fk.LCD, _ = strconv.Atoi(replaced)
	} else { // then it must be a plain number.
		num, _ := strconv.Atoi(key)
		fk.LCD = fk.LCD*10 + num
	}
}

func GetFancyKeyboard(inputFile string) FancyKeyboard {
	raw := utils.GetContents(inputFile)
	rawKeys := strings.Split(raw[0], " ")

	kbd := FancyKeyboard{}
	for _, rawKey := range rawKeys {
		kbd.Keys = append(kbd.Keys, rawKey[1:len(rawKey)-1]) // remove the '[' and ']' characters
	}

	fmt.Println("GetFancyKeyboard:", kbd)
	return kbd
}

func partA(inputFile string) int {
	kbd := GetFancyKeyboard(inputFile)
	reachable := map[int]bool{0: true} // 0 is reachable by doing nothing

	// try out all the 1-key sequences:
	for _, i1 := range kbd.Keys {
		kbd.LCD = 0
		kbd.HandleKey(i1)
		reachable[kbd.LCD] = true
	}

	// try out all the 2-key sequences:
	for _, i1 := range kbd.Keys {
		for _, i2 := range kbd.Keys {
			kbd.LCD = 0
			kbd.HandleKey(i1)
			kbd.HandleKey(i2)
			reachable[kbd.LCD] = true
		}
	}

	// Finally, try out all the 3-key sequences:
	for _, i1 := range kbd.Keys {
		for _, i2 := range kbd.Keys {
			for _, i3 := range kbd.Keys {
				kbd.LCD = 0
				kbd.HandleKey(i1)
				kbd.HandleKey(i2)
				kbd.HandleKey(i3)
				reachable[kbd.LCD] = true
			}
		}
	}

	sum := 0
	for key := range reachable {
		sum += key
	}
	fmt.Println(sum)
	return sum
}
