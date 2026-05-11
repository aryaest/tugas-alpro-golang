package main

import (
	"math"

	"github.com/fogleman/gg"
)

func main() {
	const S = 1000
	dc := gg.NewContext(S, S)
	dc.SetRGB(0, 0, 0) // Background Hitam
	dc.Clear()

	var a, b float64 = 0, 0
	x, y := S/2.0, S/2.0 // Mulai dari tengah
	angle := 0.0

	dc.SetRGB(0, 1, 0) // Warna Hijau
	dc.SetLineWidth(1)

	for b < 200 {
		// Logika matematika untuk menentukan koordinat tujuan
		newX := x + a*math.Cos(angle)
		newY := y + a*math.Sin(angle)

		dc.LineTo(newX, newY)

		// Update nilai seperti di kode Python-mu
		x, y = newX, newY
		a += 3
		angle += b * (math.Pi / 180) // Konversi derajat ke radian
		b += 1
	}

	dc.Stroke()
	dc.SavePNG("spiral_golang.png") // Hasilnya jadi file gambar
}
