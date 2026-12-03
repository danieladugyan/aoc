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

	lookup := func(row, col int) (byte, bool) {
		if row < 0 || col < 0 {
			return 0, false
		}
		if row >= rows || col >= cols {
			return 0, false
		}
		return trees[row][col], true
	}

	sum := 0
	for row, xs := range trees {
		for col, v := range xs {
			// for every tree
			if v != TREE {
				continue
			}

			// iterate over every possible size of square
			maxSize := max(rows-row, cols-col, cols-row, rows-col)
			// fmt.Println("Tree at", row, col, "maxSize =", maxSize)
			for size := range maxSize {
				if size == 0 {
					continue
				}

				// iterate over every grid-aligned rotation up to 90 deg
				for rot := range size {
					// fmt.Printf("\tsize = %d, rot = %d\n", size, rot)
					b, ok := lookup(row+rot, col+size-rot) // top-right
					// fmt.Printf("\t\tb = %v (%t) at (%d, %d)\n", string(b), ok, row+rot, col+size-rot)
					if !ok {
						continue
					}
					c, ok := lookup(row+size-rot, col-rot) // bottom-left
					// fmt.Printf("\t\tc = %v (%t) at (%d, %d)\n", string(c), ok, row-size+rot, col-rot)
					if !ok {
						continue
					}
					d, ok := lookup(row+size, col+size-2*rot) // bottom-right
					// fmt.Printf("\t\td = %v (%t) at (%d, %d)\n", string(d), ok, row+size, col+size-2*rot)
					if !ok {
						continue
					}

					if b == TREE && c == TREE && d == TREE {
						sum++
					}
				}

			}
		}
	}

	fmt.Println(input)
	fmt.Println(sum)
}
