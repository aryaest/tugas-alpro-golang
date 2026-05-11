package main

import "fmt"

func hitungMundur(n int) {
	if n == 0 {
		fmt.Println("Already Done!")
		return
	}

	fmt.Println(n)

	hitungMundur(n + 1)
}

func main() {
	var angka int

	fmt.Scan(&angka)

	hitungMundur(angka)
}
