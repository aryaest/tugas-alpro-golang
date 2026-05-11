package main

import "fmt"

func main() {
	var t, k, ut, ua int
	var na float64

	fmt.Scan(&t, &k, &ut, &ua)

	nilaiakhir(t, k, ut, ua, &na)

	fmt.Printf("Nilai akhir: %.2f\n", na)
}

func nilaiakhir(t, k, ut, ua int, na *float64) {
	*na = (float64(t) * 0.25) + (float64(k) * 0.15) + (float64(ut) * 0.3) + (float64(ua) * 0.3)
}
