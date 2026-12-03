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

	fmt.Println(findDistance(program, 0))

	if err := scanner.Err(); err != nil {
		fmt.Println(err)
	}
}

func findDistance(program []string, position int) int {
	if len(program) == 0 {
		return 0
	}

	var distance int
	j := indexInStringArray(waypoints, program[0])

	if j < position {
		distance = len(waypoints) - position + j
	} else if j > position {
		distance = j - position
	} else {
		distance = 6
	}

	return distance + findDistance(program[1:], (position + distance) % len(waypoints))
}

func indexInStringArray(array []string, value string) int {
	for i, v := range array {
		if v == value {
			return i
		}
	}
	return -1
}
