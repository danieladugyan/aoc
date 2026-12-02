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

	sum := 0
	curr := 0
	for _, d := range program {
		next := pos[d]
		cost := next - curr
		if cost <= 0 {
			cost += 6
		}
		// fmt.Printf("curr = %d, next = %d, cost = %d, sum = %d\n", curr, next, cost, sum)
		sum += cost
		curr = next
	}
	fmt.Println(sum)
}
