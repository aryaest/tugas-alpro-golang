package main

import "fmt"

func main() {
	var a, b, c, min, max float64
	fmt.Scan(&a, &b, &c)

	if a == b || b == c || a == c {
		fmt.Print("Terdapat 2 atau 3 nilai sama")
	} else {
		if a > b {
			min = b
			max = a
		} else {
			min = a
			max = b
		}
	}
	if max < c {
		max = c
	}
	if min > c {
		min = c
	}
	fmt.Println("Terbesar", max)
	fmt.Println("Terkecil", min)
}
