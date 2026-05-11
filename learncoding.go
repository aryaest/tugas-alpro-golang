package main

import "fmt"

func main() {
	var angka int
	fmt.Println("Masukan sebuah angka: ")
	fmt.Scan(&angka)

	if angka%2 == 0 {
		fmt.Printf("%d adalah angka genap.\n", angka)
		fmt
	}

}