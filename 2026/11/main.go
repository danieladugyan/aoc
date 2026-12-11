package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	data, _ := os.ReadFile("input.txt")
	input := strings.SplitSeq(strings.TrimSpace(string(data)), "\n")

	acc := 2026
	for row := range input {
		row := row[6:]
		parts := strings.Split(row, " if ")
		fmt.Println(row)

		calculation := parts[0]
		var f func()
		var x int
		if calculation[:3] == "acc" {
			x, _ = strconv.Atoi(calculation[6:])
			f = func() {
				acc += x
			}
			// fmt.Printf("\tacc += %d (%d)\n", x, acc)
		} else {
			fmt.Sscanf(calculation, "%d", &x)
			f = func() {
				acc = x - acc
			}
			// fmt.Printf("\tacc = x - acc %d (%d)\n", x, acc)
		}

		if len(parts) > 1 {
			guard := parts[1]
			cmp, _ := strconv.Atoi(guard[6:])
			sign := guard[4]
			// fmt.Printf("\t\tacc=%d,sign=%q,cmp=%d\n", acc, sign, cmp)
			if sign == '<' && acc < cmp {
				// fmt.Println("\t\t\texecuting!")
				f()
			} else if sign == '>' && acc > cmp {
				// fmt.Println("\t\t\texecuting!")
				f()
			}
		} else {
			// fmt.Println("\t\texecuting!")
			f()
		}
	}
	fmt.Println(acc)
}
