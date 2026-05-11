package main

import "fmt"

func getFirstAndLast(n int) {
	var lastDigit, firstDigit int

	lastDigit = n % 10

	firstDigit = n

	for firstDigit >= 10 {
		firstDigit = firstDigit / 10
	}

	fmt.Printf("Angka Pertama: %v\n", firstDigit)
	fmt.Printf("Angka Terakhir: %v\n", lastDigit)
}

func main() {
	var input int

	fmt.Print("Masukan angka: ")
	fmt.Scan(&input)

	getFirstAndLast(input)
}
