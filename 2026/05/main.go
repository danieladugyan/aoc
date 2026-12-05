package main

import (
	"fmt"
	"strconv"
	"strings"
)

func makeAppend(n int) func(curr int) int {
	f := func(curr int) int {
		a := strconv.Itoa(curr)
		a += strconv.Itoa(n)
		b, _ := strconv.Atoi(a)
		return b
	}
	return f
}

func makeMultiply(n int) func(curr int) int {
	f := func(curr int) int {
		return curr * n
	}
	return f
}

func makeDivide(n int) func(curr int) int {
	f := func(curr int) int {
		return curr / n
	}
	return f
}

func makeReplace(old, new int) func(curr int) int {
	f := func(curr int) int {
		a := strconv.Itoa(curr)
		a = strings.ReplaceAll(a, strconv.Itoa(old), strconv.Itoa(new))
		b, _ := strconv.Atoi(a)
		return b
	}
	return f
}

func oct(curr int) int {
	a := strconv.FormatInt(int64(curr), 8)
	b, _ := strconv.Atoi(a)
	return b
}

func bksp(curr int) int {
	a := strconv.Itoa(curr)
	a = a[:len(a)-1]
	if a == "" {
		return 0
	}
	b, _ := strconv.Atoi(a)
	return b
}

func main() {
	// aqqend := makeAppend(3)
	// multiply := makeMultiply(11)
	// divide := makeDivide(7)
	// replace := makeReplace(1, 8)
	// fmt.Println("[A]", aqqend(0), aqqend(aqqend(0)))
	// fmt.Println("[*A]", multiply(0), multiply(123))
	// fmt.Println("[/A]", divide(118), divide(divide(118)))
	// fmt.Println("[A->B]", replace(101))
	// fmt.Println("[oct]", oct(123), oct(oct(123)))
	// fmt.Println("[bksp]", bksp(26), bksp(bksp(26)))

	// initialize an empty set
	// dfs through every possible action
	// for each (intermediate) number, add it to the set

	// sample: [9] [*9] [/2] [1->9] [oct] [bksp]
	// app9 := makeAppend(9)
	// mul9 := makeMultiply(9)
	// div2 := makeDivide(2)
	// rep1w9 := makeReplace(1, 9)
	// actions := []func(int) int{app9, mul9, div2, rep1w9, oct, bksp}

	// input: <redacted>
	mul5 := makeMultiply(5)
	mul6 := makeMultiply(6)
	app1 := makeAppend(1)
	rep0w8 := makeReplace(0, 8)
	app7 := makeAppend(7)
	div3 := makeDivide(3)
	rep1w9 := makeReplace(1, 9)
	actions := []func(int) int{mul5, mul6, app1, rep0w8, app7, div3, rep1w9, oct, bksp}

	set := make(map[int]struct{})
	var recurse func(curr int)
	recurse = func(curr int) {
		if _, ok := set[curr]; ok {
			return
		}
		set[curr] = struct{}{}
		for _, a := range actions {
			next := a(curr)
			if len(strconv.Itoa(next)) > 4 {
				continue
			}
			recurse(next)
		}
	}
	recurse(0)

	sum := 0
	for k := range set {
		sum += k
	}
	fmt.Println(set, sum)
}
