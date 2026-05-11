package main

import "fmt"

func reverseAngka(n int) int {
	var res, remainder int

	res = 0

	for n > 0 {
		remainder = n % 10

		res = (res * 10) + remainder

		n = n / 10
	}
	return res
}

func main() {
	var input, hasil int
	fmt.Print("Masukan angka: ")
	fmt.Scan(&input)

	hasil = reverseAngka(input)
	fmt.Printf("Hasil reverse: %d\n", hasil)

}
