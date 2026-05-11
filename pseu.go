package main

import "fmt"

func main() {
	var bilangan int
	fmt.Scan(&bilangan)
	switch bilangan {
	case 1:
		fmt.Println("Minggu")
	case 2:
		fmt.Println("Senin")
	case 3:
		fmt.Println("Selasa")
	default:
		fmt.Println("Libur")
	}
}
