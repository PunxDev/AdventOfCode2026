package main

import (
	"fmt"
	"log"
	"os"
	"bufio"
)

func main() {
	var forestMap [][]rune

	file, err := os.Open("input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for i := 0;scanner.Scan();i++ {
		line := scanner.Text()

		var row []rune

		for _, r := range line {
			row = append(row, r)
		}

		forestMap = append(forestMap, row)
	}

	fmt.Printf("Forest map is %d by %d\n", len(forestMap), len(forestMap[0]))

	numSquares := 0

	for i := 0; i < len(forestMap); i++ {
		for j := 0; j < len(forestMap[i]); j++ {
			//fmt.Printf("i: %d, and j: %d\n", i, j)
			//Current i and j is what we're checking against

			/*
			Basic algorithm:
			1) Treat starting position as potential top left corner.
			2) Proceed right until hitting another tree.
			3) Determine distance between origin (top left corner) and new tree (top right corner)
			4) Check down the map that distance for trees below both
			5) If both find trees, that's a square
			*/
			if forestMap[i][j] != '#' { continue }

			for rightCornerCheckPoint := j + 1; rightCornerCheckPoint < len(forestMap[i]); rightCornerCheckPoint++ {
				//fmt.Printf("right corner check: %d\n", rightCornerCheckPoint)
				if forestMap[i][rightCornerCheckPoint] == '#' {
					distance := rightCornerCheckPoint - j

					if i + distance < len(forestMap) {
						bottomLeftCorner := forestMap[i + distance][j]
						bottomRightCorner := forestMap[i + distance][rightCornerCheckPoint]

						if bottomLeftCorner == '#' && bottomRightCorner == '#' {
							//Square hit!

							numSquares++
						}

					}

				}

			}
		}
	}

	fmt.Printf("num of squares (non-rotated): %d\n", numSquares)

	numSquares = 0

	for i := 0; i < len(forestMap); i++ {
		for j := 0; j < len(forestMap[i]); j++ {
			//fmt.Printf("i: %d, and j: %d\n", i, j)
			//Current i and j is what we're checking against

			/*
			Basic algorithm:
			1) Treat starting position as potential top left corner.
			2) Check right and down slice of the map for hit.
			3) Determine distance between origin (top left corner) and new tree (top right corner)
			4) Check across the map using the transformation for trees below both
			5) If both find trees, that's a square
			*/
			if forestMap[i][j] != '#' { continue }

			for rightCornerI := i; rightCornerI < len(forestMap); rightCornerI++ {
				for rightCornerJ := j + 1; rightCornerJ < len(forestMap[rightCornerI]); rightCornerJ++ {
					//fmt.Printf("right corner check: %d\n", rightCornerCheckPoint)
					if forestMap[rightCornerI][rightCornerJ] == '#' {
						deltaI := rightCornerI - i
						deltaJ := rightCornerJ - j
						
						//bottom right corner, increase i by change in j, decrease j by change in i

						bottomRightI := rightCornerI + deltaJ
						bottomRightJ := rightCornerJ - deltaI

						if checkIBounds(forestMap, bottomRightI) && checkJBounds(forestMap, bottomRightJ) {
							if forestMap[bottomRightI][bottomRightJ] == '#' {
								//bottom left corner, decrease i by change in i, decrease j by change in j

								bottomLeftI := bottomRightI - deltaI
								bottomLeftJ := bottomRightJ - deltaJ

								if checkIBounds(forestMap, bottomLeftI) && checkJBounds(forestMap, bottomLeftJ) {
									if forestMap[bottomLeftI][bottomLeftJ] == '#' {
										//hit!!
										numSquares++
									}
								}

							}
						}
					}

				}
			}
		}
	}

	fmt.Printf("num of squares (rotations included): %d\n", numSquares)
}

func checkIBounds(forestMap [][]rune, i int) bool {
	if i >= 0 && i < len(forestMap) {
		return true
	} else { return false }
}


func checkJBounds(forestMap [][]rune, i int) bool {
	if i >= 0 && i < len(forestMap[0]) {
		return true
	} else { return false }
}
