package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	data, _ := os.ReadFile("input.txt")
	program := []byte(strings.TrimSpace(string(data)))

	waypoints := []byte("roygbv")
	n := len(waypoints)
	pos := make(map[byte]int, n)
	for i, v := range waypoints {
		pos[v] = i
	}
	counts := make(map[int]int)
	for _, d := range program {
		counts[pos[d]] += 1
	}

	sum := 0
	curr := 0
	next := 0

	streak := 0
	for {
		if counts[next] == 0 {
			next = next - 1
			if next < 0 {
				next += 6
			}
			streak += 1
			if streak < n {
				continue
			} else {
				break
			}
		}
		counts[next] -= 1
		cost := next - curr
		if cost <= 0 {
			cost += 6
		}
		sum += cost
		curr = next
	}
	fmt.Println(sum)
}
