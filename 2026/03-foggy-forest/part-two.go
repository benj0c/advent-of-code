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
				for offset := 0; offset <= k - 1; offset++ {
					if (j+offset>= len(area[i]) || i+offset >= len(area) || j+k-offset < 0 || i+k-offset < 0) {
						break
					}

					if area[i][j+offset] == "#" && area[i+offset][j+k] == "#" && area[i+k][j+k-offset] == "#" && area[i+k-offset][j] == "#" {
						result++
						continue
					}
				}
			}
		}
	}

	fmt.Println(result)

	if err := scanner.Err(); err != nil {
		fmt.Println(err)
	}
}
