package main

import (
	"cmp"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

type p struct {
	k int
	v int
}

func main() {
	data, _ := os.ReadFile("input.txt")
	nums := strings.Split(strings.TrimSpace(string(data)), "\n")

	m := make(map[int]int)
	for _, v := range nums {
		num, _ := strconv.Atoi(v)
		m[num] += 1
	}

	xs := make([]p, 0)
	for k, v := range m {
		xs = append(xs, p{k: k, v: v})
	}

	slices.SortFunc(xs, func(a, b p) int {
		return cmp.Compare(a.v, b.v)
	})

	top := xs[:3]
	prod := 1
	for _, a := range top {
		prod = prod * a.k
	}
	fmt.Println(prod)
}
