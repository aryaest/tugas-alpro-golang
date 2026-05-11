package main

import "fmt"

func main() {
	var h1, h2, h3 int
	var j1, j2, j3 float64
	fmt.Scan(&h1, &h2, &h3)
	j1 = float64(h1) * 1.05
	j2 = float64(h2) * 1.05
	j3 = float64(h3) * 1.05
	fmt.Println(j1, j2, j3)
}
