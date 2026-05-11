package main

import (
	"fmt"
)

// Struktur untuk menyimpan data bangunan
type Bangunan struct {
	Panjang float64
	Lebar   float64
	Tinggi  float64
	Densitas float64 // kg/m³
}

// Fungsi untuk menghitung volume
func (b Bangunan) HitungVolume() float64 {
	return b.Panjang * b.Lebar * b.Tinggi
}

// Fungsi untuk menghitung berat
func (b Bangunan) HitungBerat() float64 {
	volume := b.HitungVolume()
	return volume * b.Densitas
}

func main() {
	fmt.Println("=== SOAL 1: GEOMETRI - VOLUME DAN BERAT BANGUNAN ===\n")

	// Contoh 1: Bangunan dengan material beton (densitas ~2400 kg/m³)
	bangunan1 := Bangunan{
		Panjang:  10.0,
		Lebar:    8.0,
		Tinggi:   5.0,
		Densitas: 2400.0,
	}

	volume1 := bangunan1.HitungVolume()
	berat1 := bangunan1.HitungBerat()

	fmt.Printf("Bangunan 1 (Beton):\n")
	fmt.Printf("  Dimensi: %.1f m × %.1f m × %.1f m\n", bangunan1.Panjang, bangunan1.Lebar, bangunan1.Tinggi)
	fmt.Printf("  Volume: %.2f m³\n", volume1)
	fmt.Printf("  Berat: %.2f kg (%.2f ton)\n\n", berat1, berat1/1000)