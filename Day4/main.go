package main

import (
	"fmt"
	"log"
	"os"
	"bufio"
	"strings"
)

func main() {
	totalInstructions := 0

	var massiveBarcode strings.Builder

	file, err := os.Open("input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for i := 0;scanner.Scan();i++ {
		line := scanner.Text()
		massiveBarcode.WriteString(line)

		totalInstructions += getMiniumRequiredInstructions(line)
	}

	fmt.Printf("Total required instructions: %d\n", totalInstructions)

	massiveBarcodeTotal := getMiniumRequiredInstructions(massiveBarcode.String())

	fmt.Printf("Total required instructions for massive barcode: %d\n", massiveBarcodeTotal)
}

func isPatternGoodForMinimumSequenceLen(sequenceLen int, pattern string) bool {
	runeMap := make([]byte, sequenceLen)

	for i := 0; i < len(pattern); i++ {
		r := pattern[i]

		if r ==  '?' { continue }

		repeatingPos := i % sequenceLen

		if runeMap[repeatingPos] != 0 && runeMap[repeatingPos] != r { return false }

		runeMap[repeatingPos] = r
	}

	return true
}

func getMiniumRequiredInstructions(pattern string) int {
	//minimum potential value is 1, maximum potential value is the length of the pattern
	for sequenceLen := 1; sequenceLen <= len(pattern); sequenceLen++ {
		if isPatternGoodForMinimumSequenceLen(sequenceLen, pattern) { return sequenceLen }
	}

	return 0
}

