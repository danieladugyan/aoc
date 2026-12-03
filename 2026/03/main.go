package main

import (
	"fmt"
	"os"
	"strings"
)

const TREE = byte('#')
const GROUND = byte('.')

func main() {
	data, _ := os.ReadFile("input.txt")
	input := strings.Split(strings.TrimSpace(string(data)), "\n")
	trees := make([][]byte, len(input))
	for i, row := range input {
		trees[i] = []byte(row)
	}

	rows := len(trees)
	cols := len(trees[0])

	sum := 0
	for row, xs := range trees {
		for col, v := range xs {
			if v != TREE {
				continue
			}

			remaining := min(rows-row, cols-col)
			// fmt.Println(row, col, v == TREE)
			for d := range remaining {
				if d == 0 {
					continue
				}

				if trees[row][col+d] == TREE &&
					trees[row+d][col] == TREE &&
					trees[row+d][col+d] == TREE {
					sum++
					// fmt.Printf("\t(%d, %d) (%d, %d)\n", row, col, row+d, col+d)
				}
			}
		}
	}

	fmt.Println(input)
	fmt.Println(sum)
}
