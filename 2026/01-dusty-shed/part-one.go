package main

import (
	"fmt"
	"os"
	"bufio"
	"strconv"
	"sort"
)

type KV struct {
	Key   int
	Value int
}

func main() {
	var list = map[int]int{}
	var sortedValues []int
	var result int

	file, err := os.Open("input.txt")
	if err != nil {
		fmt.Println(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		value, _ := strconv.Atoi(scanner.Text())
		list[value]++
	}

	for _, p := range SortByValueDesc(list) {
		sortedValues = append(sortedValues, p.Key)
	}

	result = sortedValues[0] * sortedValues[1] * sortedValues[2]

	fmt.Println(result)

	if err := scanner.Err(); err != nil {
		fmt.Println(err)
	}
}

func SortByValueDesc(m map[int]int) []KV {
	pairs := make([]KV, 0, len(m))
	for k, v := range m {
		pairs = append(pairs, KV{k, v})
	}

	sort.Slice(pairs, func(i, j int) bool {
		if pairs[i].Value != pairs[j].Value {
			return pairs[i].Value > pairs[j].Value
		}
		return pairs[i].Key < pairs[j].Key
	})

	return pairs
}
