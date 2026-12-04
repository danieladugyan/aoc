package main

import (
	"fmt"
	"os"
	"strings"
)

func equal(s1, s2 []byte) bool {
	for i := 0; i < len(s1) && i < len(s2); i++ {
		if s1[i] != s2[i] {
			if s1[i] == '?' {
				s1[i] = s2[i]
				continue
			}
			if s2[i] == '?' {
				continue
			}
			return false
		}
	}
	return true
}

func compare(window []byte, barcode []byte, i int) bool {
	w := len(window)
	n := len(barcode)
	barcodeWindow := barcode[i*w : min(i*w+w, n)]

	// fmt.Printf("%v [%v:%v] window=%v, barcode=%v ", strings.Repeat("\t", i), i*w, min(i*w+w, n), string(window), string(barcodeWindow))

	if equal(window, barcodeWindow) {
		if (i+1)*w >= n {
			// fmt.Println("same!")
			return true
		} else {
			// fmt.Println()
			return compare(window, barcode, i+1)
		}
	}

	// fmt.Println()
	return false
}

func main() {
	data, _ := os.ReadFile("input.txt")
	input := strings.Split(strings.TrimSpace(string(data)), "\n")

	// for each barcode
	sum := 0
	for _, barcode := range input {
		fmt.Println(barcode, len(barcode), "sum =", sum)
		n := len(barcode)
		for w := 1; w <= n; w++ {
			window := barcode[:w]
			if compare([]byte(window), []byte(barcode), 0) {
				sum += w
				break
			}
		}
	}
	fmt.Println(sum)
}
