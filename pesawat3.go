package main

import "fmt"

type Pesawat struct {
	kode int
}

// Fungsi Rekursif untuk mencari digit paling depan
func ambilDigitPertama(n int) int {
	// Base case: kalau angka sudah satuan, berarti itu digit pertamanya
	if n < 10 {
		return n
	}
	// Rekursif: buang angka paling belakang terus sampai sisa satu angka
	return ambilDigitPertama(n / 10)
}

func main() {
	var p1 Pesawat
	var digitPertama, digitTerakhir int

	fmt.Print("Masukkan kode pesawat: ")
	fmt.Scan(&p1.kode)

	// Cara ambil digit terakhir paling gampang pakai Modulo 10
	digitTerakhir = p1.kode % 10

	// Ambil digit pertama pakai fungsi rekursif
	digitPertama = ambilDigitPertama(p1.kode)

	if digitPertama == digitTerakhir {
		fmt.Println("Pesawat Spesial!")
	} else {
		fmt.Println("Pesawat Biasa.")
	}
}
