package main

import (
	"fmt"
	"os"
	"bufio"
	"strings"
	"math"
)

func main() {
	var area = [][]string{}

	file, err := os.Open("input.txt")
	if err != nil {
		fmt.Println(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		area = append(area, strings.Split(scanner.Text(), ""))
	}

	result := 0
	for i := 0; i < len(area) - 1; i++ {
		for j := 0; j < len(area[i]) - 1; j++ {
			for k := 1; k < int(math.Min(float64(len(area) - i), float64(len(area[i]) - j))); k++ {
				if area[i][j] == "#" && area[i][j+k] == "#" && area[i+k][j] == "#" && area[i+k][j+k] == "#" {
					result++
					continue
				}
			}
		}
	}

	fmt.Println(result)

	if err := scanner.Err(); err != nil {
		fmt.Println(err)
	}
}
