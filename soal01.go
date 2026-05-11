package main

import "fmt"

const NMAX int = 999

type Rapot struct {
	matkul string
	nilai  int
}

type TabRapot [NMAX]Rapot

func inputDataRapot(rapot *TabRapot, n int) {
	/**
	 * I.S : array kosong bertipekan Rapot dan n bilangan bulat
	 * F.S : mengisi array dengan inputan user
	 */
	var i int
	for i = 0; i < n; i++ {
		fmt.Scan(&rapot[i].matkul, &rapot[i].nilai)
	}
}

func showAndCheckDataX(rapot TabRapot, n int, x int) {
	/**
	 * I.S    : array yang berisi data Rapot, n dan x bilangan bulat
	 * Proses : mencari nilai rapot yang sama dengan x
	 * F.S    : mencetak nama matkul dan nilai yang sesuai dengan proses, dan memberi tahu data ada atau tidak
	 */
	var i int
	var found bool
	
	found = false
	for i = 0; i < n; i++ {
		if rapot[i].nilai == x {
			fmt.Println(rapot[i].matkul, rapot[i].nilai)
			found = true
		}
	}
	
	if found {
		fmt.Println("Data ditemukan!")
	} else {
		fmt.Println("Data tidak ditemukan!")
	}
}

func main() {
	var n, x int
	var rapot TabRapot
	
	fmt.Scan(&n)
	inputDataRapot(&rapot, n)
	fmt.Scan(&x)
	
	showAndCheckDataX(rapot, n, x)
}