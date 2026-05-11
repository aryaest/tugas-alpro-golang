package main

import "fmt"

func main() {
	// SOAL 2: Operasi Matematika Dasar
	// Buat program kalkulator sederhana

	angka1 := 10
	angka2 := 3

	fmt.Println("=== KALKULATOR SEDERHANA ===")
	fmt.Println("Angka 1:", angka1)
	fmt.Println("Angka 2:", angka2)
	fmt.Println()

	// Penjumlahan
	hasil_tambah := angka1 + angka2
	fmt.Println("Penjumlahan:", angka1, "+", angka2, "=", hasil_tambah)

	// Pengurangan
	hasil_kurang := angka1 - angka2
	fmt.Println("Pengurangan:", angka1, "-", angka2, "=", hasil_kurang)

	// Perkalian
	hasil_kali := angka1 * angka2
	fmt.Println("Perkalian:", angka1, "*", angka2, "=", hasil_kali)

	// Pembagian
	hasil_bagi := angka1 / angka2
	fmt.Println("Pembagian:", angka1, "/", angka2, "=", hasil_bagi)

	// Sisa pembagian (modulo)
	hasil_sisa := angka1 % angka2
	fmt.Println("Sisa pembagian:", angka1, "%", angka2, "=", hasil_sisa)
}
