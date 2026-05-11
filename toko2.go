package main

import "fmt"

func main() {
	var r1, r2, r3 int
	var fr1, fr2, fr3 float64
	fmt.Scan(&r1, &r2, &r3)
	fr1 = float64(r1) * 1.05
	fr2 = float64(r2) * 1.05
	fr3 = float64(r3) * 1.05
	fmt.Println(fr1, fr2, fr3)
}
