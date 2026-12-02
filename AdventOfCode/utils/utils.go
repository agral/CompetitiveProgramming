package utils

import (
	"bufio"
	"log"
	"os"
	"strconv"
)

func GetContents(filepath string) []string {
	fileHandle, err := os.Open(filepath)
	if err != nil {
		log.Fatal(err)
	}
	defer fileHandle.Close()

	scanner := bufio.NewScanner(fileHandle)
	ans := []string{}
	for scanner.Scan() {
		ans = append(ans, scanner.Text())
	}

	err = scanner.Err()
	if err != nil {
		log.Fatal(err)
	}

	return ans
}

func GetContentsInt(filepath string) []int {
	contents := GetContents(filepath)

	ans := make([]int, len(contents))
	for i, s := range contents {
		num, err := strconv.Atoi(s)
		if err != nil {
			log.Fatalf("Not a number: %v\n", s)
		}
		ans[i] = num
	}
	return ans
}
