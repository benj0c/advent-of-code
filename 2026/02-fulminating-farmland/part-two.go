package main

import (
	"fmt"
	"os"
	"bufio"
	"strings"
)

var waypoints = []string {"r", "o", "y", "g", "b", "v"}

func main() {
	program := []string{}

	file, err := os.Open("input.txt")
	if err != nil {
		fmt.Println(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		program = strings.Split(scanner.Text(), "")
	}

	fmt.Println(findFurthestDistance(program, 0))

	if err := scanner.Err(); err != nil {
		fmt.Println(err)
	}
}

func findFurthestDistance(program []string, position int) int {
	if len(program) == 0 {
		return 0
	}

	var distance int
	var j int

	n := len(waypoints)
	for i := 0; i < len(waypoints); i++ {
		j = indexInStringArray(program, waypoints[((position-i)%n + n) % n])

		if j != -1 {
			distance = len(waypoints) - i
			break
		}
	}

	return distance + findFurthestDistance(RemoveAt(program, j), (position + distance) % len(waypoints))
}

func indexInStringArray(array []string, value string) int {
	for i, v := range array {
		if v == value {
			return i
		}
	}
	return -1
}

func RemoveAt(s []string, i int) []string {
	if i < 0 || i >= len(s) {
		return s
	}
	return append(s[:i], s[i+1:]...)
}
