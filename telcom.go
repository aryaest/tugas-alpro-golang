package main

import "fmt"

func isDigit(c byte) bool {
	var valid bool
	if c >= '0' && c <= '9' {
		valid = true
	} else {
		valid = false
	}
	return valid
}

func hitungDigitRek(nomor string, posisi int) int {
	var jumlah int

	if posisi == len(nomor) {
		return 0
	}

	if isDigit(nomor[posisi]) == true {
		jumlah = 1 + hitungDigitRek(nomor, posisi+1)
	} else {
		jumlah = hitungDigitRek(nomor, posisi+1)
	}

	return jumlah
}
func awalanValid(nomor string) bool {
	var valid bool
	var panjang int

	panjang = len(nomor)

	if panjang >= 2 && nomor[0] == '0' && nomor[1] == '8' {
		valid = true
	} else if panjang >= 3 && nomor[0] == '+' && nomor[1] == '6' && nomor[2] == '2' {
		valid = true
	} else {
		valid = false
	}

	return valid
}

func validasiNomor(nomor string) bool {
	var isValid, isPrefixValid bool
	var posisiMulai, jumlahDigit, panjangTotal int

	isPrefixValid = awalanValid(nomor)
	panjangTotal = len(nomor)

	if isPrefixValid == false {
		isValid = false
		return isValid
	}

	if nomor[0] == '0' && nomor[1] == '8' {
		posisiMulai = 2
	} else {
		posisiMulai = 3
	}

	jumlahDigit = hitungDigitRek(nomor, posisiMulai)

	if jumlahDigit >= 9 && jumlahDigit <= 12 && (panjangTotal-posisiMulai == jumlahDigit) {
		isValid = true
	} else {
		isValid = false
	}

	return isValid
}

func main() {
	var nomor string
	var hasilValidasi bool

	fmt.Scan(&nomor)

	hasilValidasi = validasiNomor(nomor)

	if hasilValidasi == true {
		fmt.Println("VALID")
	} else {
		fmt.Println("TIDAK VALID")
	}
}
