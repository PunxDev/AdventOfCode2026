package main

import (
	"fmt"
	"log"
	"os"
	"strings"
)

func main() {
	waypointPattern := "roygbv"
	position := 0

	totalDistance := 0

	file, err := os.ReadFile("input.txt")
	if err != nil {
		log.Fatal(err)
	}

	robotInstructions := strings.TrimSpace(string(file))
	fmt.Printf("robot instructions length: %d\n", len(robotInstructions))

	reordered := reorderInput(robotInstructions)

	//for i, v := range robotInstructions {
	for i, v := range reordered {
		if v == 0 {
			break
		}

		fmt.Printf("Idx: %d, Char: %c\n", i, rune(v))
		distance := 0

		if distance == 0 && v == []rune(waypointPattern)[position] {
			//this covers the case where 2 waypoints of the same kind are next to each other
			position = (position + 1) % len(waypointPattern)
			distance++
		}

		for v != []rune(waypointPattern)[position] {
			position = (position + 1) % len(waypointPattern)
			distance++
		}

		totalDistance += distance
		fmt.Printf("Hit %c, distance %d, total distance %d\n", v, distance, totalDistance)
	}
	fmt.Printf("exited loop\n")

	fmt.Printf("%d\n", totalDistance)
}

func reorderInput(input string) string {
	occurences := make(map[rune]int)
	
	for _, v := range input {
		if v == 0 {
			break
		}

		_, ok := occurences[v]
		if ok {
			occurences[v]++
		} else {
			occurences[v] = 1
		}
	}

	var reorderedInput strings.Builder


	waypointPattern := "rvbgyo"

	for _, v := range waypointPattern {
		val := occurences[v]
		for i := 0; i < val; i++ {
			reorderedInput.WriteRune(v)
		}
	}

	fmt.Println("Reordered input len: %d\n", len(reorderedInput.String()))
	fmt.Println(reorderedInput.String())

	return reorderedInput.String()
}
