package main

import "fmt"

func nilaiAkhir(tugas, kuis, uts, uas int, na *float64) {
	// I.S terdefinisi nilai tugas, kuis, uts, dan uas dari seorang mahasiswa serta na yang menampung nilai akhir mahasiswa

	*na = (float64(tugas) * 0.25) + (float64(kuis) * 0.25) + (float64(uts) * 0.25) + (float64(uas) * 0.3)
}

func main() {
	var t, k, ut, ua int
	var hasil float64

	fmt.Scan(&t, &k, &ut, &ua)

	nilaiAkhir(t, k, ut, ua, &hasil)

	fmt.Println(hasil)
}
