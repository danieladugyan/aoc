package main

import (
	"fmt"
	"os"
	"slices"
	"strings"
)

func main() {
	data, _ := os.ReadFile("input.txt")
	input := strings.Split(strings.TrimSpace(string(data)), "\n")

	var seed string
	var start, length int
	fmt.Sscanf(input[0], "Seed: %s\n", &seed)
	fmt.Sscanf(input[1], "Password start: %d\n", &start)
	fmt.Sscanf(input[2], "Password length: %d\n", &length)

	fmt.Println(seed, start, length)

	s := seed
	n := 1
	for len(s) < start+length {
		from := n - 1
		to := n + n - 1
		buf := []byte(s[from:to])
		slices.Reverse(buf)
		s += string(buf)
		// fmt.Printf("%s, s[%d:%d] = %s\n", s, from, to, string(buf))
		n++
	}
	fmt.Println(s[start-1 : start-1+length])
}
