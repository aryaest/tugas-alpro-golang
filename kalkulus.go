package main

import "fmt"

func main() {
	var i int
	var x float64
	var learningRate, turunan float64
	fmt.Scan(&x, &learningRate)

	x = 10.0 // Kita mulai tebak dari angka 10
	learningRate = 0.1

	for i = 0; i < 100; i++ {
		turunan = 6*x + 12 // Ini adalah "perasaan" kemiringan kita

		// Jika turunan positif, kita kurangi x (gerak ke kiri)
		// Jika turunan negatif, kita tambah x (gerak ke kanan)
		x = x - (learningRate * turunan)
	}

	fmt.Println(x)
}

// Hasil akhirnya x akan mendekati -2
