package main

import "fmt"

func main() {
	var a, b, x, p float64
	var status bool
	fmt.Scan(&a, &b, &p)
	x = b / a
	status = p >= x
	fmt.Println(x, status)
}
