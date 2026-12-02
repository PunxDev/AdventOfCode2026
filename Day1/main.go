package main

import (
	"bufio"
	"cmp"
	"fmt"
	"log"
	"maps"
	"os"
	"slices"
	"strconv"
)

func main() {
	occurences := make(map[int]int)

	file, err := os.Open("input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()

		num, err := strconv.Atoi(line)
		if err != nil {
			log.Fatal(err)
		}

		_, ok := occurences[num]
		if ok {
			occurences[num]++
		} else {
			occurences[num] = 1
		}

		fmt.Println(occurences[num])
	}

	nums := slices.Collect(maps.Keys(occurences))

	slices.SortFunc(nums, func(a, b int) int {
		return cmp.Compare(occurences[b], occurences[a])
	})

	result := nums[0] * nums[1] * nums[2]

	fmt.Printf("%d\n", result)

	result2 := nums[len(nums)-1] * nums[len(nums)-2] * nums[len(nums)-3]

	fmt.Printf("%d\n", result2)
}
