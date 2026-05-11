package main

import "fmt"

func countDigit(n int) int {
	if n < 10 {
		return 1
	}
	return 1 + countDigit(n/10)
}

func getNumber(n int, i int) int {
	if i == 1 {
		return n % 10
	}
	return getNumber(n/10, i-1)
}

func checkFirstLast(n int) bool {
	var totalDigit, digitPertama, digitTerakhir int
	var isSama bool

	totalDigit = countDigit(n)
	digitPertama = getNumber(n, totalDigit)
	digitTerakhir = getNumber(n, 1)

	if digitPertama == digitTerakhir {
		isSama = true
	} else {
		isSama = false
	}

	return isSama
}

func sumDigit(n int) int {
	var digitBelakang, sisaAngka, hasil int

	if n < 10 {
		return n
	}

	digitBelakang = n % 10
	sisaAngka = n / 10
	hasil = digitBelakang + sumDigit(sisaAngka)

	return hasil
}

func isPrime(n int) bool {
	var isPrima bool
	var i int

	if n == 1 || n == 2 {
		return true
	}
	if n < 1 {
		return false
	}

	isPrima = true
	for i = 2; i*i <= n; i++ {
		if n%i == 0 {
			isPrima = false
		}
	}

	return isPrima
}

func main() {
	var n int
	var totalDigit, middleIndex, middleDigit, jumlahSemua int

	fmt.Scan(&n)

	totalDigit = countDigit(n)
	middleIndex = (totalDigit / 2) + 1
	middleDigit = getNumber(n, middleIndex)
	jumlahSemua = sumDigit(n)

	if checkFirstLast(n) == false {

		fmt.Println("Pesawat merupakan pesawat berisiko.")

	} else if jumlahSemua%3 != 0 {

		fmt.Println("Pesawat tidak layak terbang.")

	} else if isPrime(middleDigit) == false {

		fmt.Println("Pesawat merupakan pesawat biasa.")

	} else {

		fmt.Println("Pesawat merupakan pesawat spesial.")
	}
}
