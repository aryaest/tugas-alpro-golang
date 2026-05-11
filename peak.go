package main

import "fmt"

func isPeak(n int) bool {
	var kanan, tengah, kiri int

	if n < 100 {
		return false
	}

	kanan = n % 10
	tengah = (n / 10) % 10
	kiri = (n / 100) % 10

	if tengah > kanan && tengah > kiri {
		return true
	}

	return isPeak(n / 10)
}

func main() {
	var bilangan int
	var ketemu bool

	fmt.Scan(&bilangan)

	ketemu = isPeak(bilangan)

	if ketemu == true {
		fmt.Println("TRUE")
	} else {
		fmt.Println("FALSE")
	}
}