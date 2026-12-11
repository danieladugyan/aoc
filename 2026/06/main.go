package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	data, _ := os.ReadFile("sample.txt")
	input := strings.SplitSeq(strings.TrimSpace(string(data)), "\n")

	m := make(map[string][]string, 0)
	for row := range input {
		parts := strings.Split(row, "-")
		source := parts[0]
		targets := strings.Split(parts[1], ",")
		m[source] = targets
		// fmt.Println("source =", source, "targets =", targets, len(targets))
	}

	fmt.Println(m)
}
