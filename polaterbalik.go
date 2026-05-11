package main

import "fmt"

func reverseAngka(x int) int {
	var digitTerakhir int
	var rev int

	for x > 0 {
		digitTerakhir = x % 10
		rev = (rev * 10) + digitTerakhir
		x = x / 10
	}
	return rev
}

func ambilGabungkanTigaDigit(x int) int {
	var sisaAwal, tigaTerakhir int
	var digit1, digit2, digit3 int
	var rev3, hasilGabung int

	if x < 1000 {
		return reverseAngka(x)
	}

	sisaAwal = x / 1000
	tigaTerakhir = x % 1000

	digit1 = tigaTerakhir % 10
	digit2 = (tigaTerakhir / 10) % 10
	digit3 = (tigaTerakhir / 100) % 10
	rev3 = (digit1 * 100) + (digit2 * 10) + digit3

	hasilGabung = (sisaAwal * 1000) + rev3
	return hasilGabung

}

func cekGanjilGenap(x int) {
	var ganjil, genap, temp, digit int

	ganjil = 0
	genap = 0
	temp = x

	for temp > 0 {
		digit = temp % 10
		if digit%2 == 0 {
			genap++
		} else {
			ganjil++
		}
		temp = temp / 10
	}

	if ganjil > genap {
		fmt.Println("Valid")
	} else {
		fmt.Println("Invalid")
	}
}

func prosesPola(n int) {
	var langkah1, hasilAkhir int

	langkah1 = reverseAngka(n)
	hasilAkhir = ambilGabungkanTigaDigit(langkah1)

	fmt.Println(hasilAkhir)
	cekGanjilGenap((hasilAkhir))
}

func main() {
	var n int

	fmt.Scan(&n)

	if n >= 1 {
		prosesPola(n)
	}
}
