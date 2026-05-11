package main

import "fmt"

func main() {
	var bilangan, digit, jumlah int
	fmt.Scan(&bilangan)
	jumlah = 0

	digit = bilangan % 10
	jumlah = jumlah + digit
	bilangan = bilangan / 10

	digit = bilangan % 10
	jumlah = jumlah + digit
	bilangan = bilangan / 10

	fmt.Println(jumlah)
}
