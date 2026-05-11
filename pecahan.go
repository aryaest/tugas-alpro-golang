package main

import "fmt"

func main() {
	var a, b, hasil1, hasil2 int
	fmt.Scan(&a, &b)
	hasil1 = a / 2000
	if (a % 2000) > 0 {
		hasil1 = hasil1 + 1
	}
	hasil2 = b / 2000
	if (b % 2000) > 0 {
		hasil2 = hasil2 + 1
	}
	fmt.Printf("PT. Alice memerlukan %d lembar USD 2,000\nPT. Bob memerlukan %d lembar USD 2,000", hasil1, hasil2)
}
