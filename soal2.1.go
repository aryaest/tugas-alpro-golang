package main

import "fmt"

type item struct {
	nama  string
	harga int
}

type tabItem [54]item

func main() {
	var n, i int
	var items tabItem
	var idx_min, idx_max int
	
	fmt.Scan(&n)
	
	for i = 0; i < n; i++ {
		fmt.Printf("Nama item: ")
		fmt.Scan(&items[i].nama)
		
		fmt.Printf("Harga: ")
		fmt.Scan(&items[i].harga)
		
		fmt.Print("\n")
	}
	
	fmt.Printf("%-20s %s\n", "Nama Item", "Harga")
	for i = 0; i < n; i++ {
		fmt.Printf("%-20s %d\n", items[i].nama, items[i].harga)
	}
	
	fmt.Print("\n")
	
	// search max and min
	idx_min = 0
	idx_max = 0
	
	for i = 0; i < n; i++ {
		if items[i].harga > items[idx_max].harga {
			idx_max = i
		} else if items[i].harga < items[idx_min].harga {
			idx_min = i
		}
	}
	
	fmt.Println("Item termahal", items[idx_max].nama) 
	fmt.Println("Item termurah", items[idx_min].nama)
}