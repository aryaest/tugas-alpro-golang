package main

import (
	"fmt"
	"math"
)

type titik struct {
	x float64
	y float64
}

func akar(x float64) float64 {
	return math.Sqrt(x)
}

func jarak(P1, P2 titik) float64 {
	
	dx := P1.x - P2.x
	dy := P1.y - P2.y
	
	return akar((dx * dx) + (dy * dy))
}

func main() {
	var p1, p2 titik

	fmt.Println("Masukkan koordinat titik pertama (x y):")
	fmt.Scan(&p1.x, &p1.y)

	fmt.Println("Masukkan koordinat titik kedua (x y):")
	fmt.Scan(&p2.x, &p2.y)

	hasil := jarak(p1, p2)

	fmt.Printf("Jarak antara kedua titik adalah: %.2f\n", hasil)
}