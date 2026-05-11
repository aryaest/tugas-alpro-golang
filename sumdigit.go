package main

import "fmt"

func main() {
	var A, B, a4, a3, a2, a1, hasil int
	fmt.Scan(&A)

	a4 = (A / 1000) % 10
	a3 = (A / 100) % 10
	a2 = (A / 10) % 10
	a1 = A % 10

	B = (a4 * 1000) + (a1 * 100) + (a2 * 10) + a3
	hasil = A + B
	fmt.Println(B, hasil)
}
