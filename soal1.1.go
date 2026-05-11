package main

import "fmt"

type game struct {
	nama	 string
	populasi int
	nilai	 float64
}

type tabGame [20]game

func main() {
	var n, k, i int
	var tab tabGame
	
	fmt.Scan(&n, &k)
	for i = 0; i < n; i++ {
		fmt.Scan(&tab[i].nama)
		
		tab[i].populasi = k / 10
		tab[i].nilai	= float64(tab[i].populasi % 1000) * 0.025
		
		if tab[i].nilai >= 5.0 {
			fmt.Printf("%s dengan tingkat kejahatan: %.2f%%\n", tab[i].nama, tab[i].nilai)
		}
		
		k = k - (k / 10)
	}
}