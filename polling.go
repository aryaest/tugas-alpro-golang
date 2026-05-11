package main

import "fmt"

func main() {
	var n, max int
	fmt.Scan(&n)
	max = n
	for n != 0 {
		if n > max {
			max = n
		}
		fmt.Scan(&n)
	}
	fmt.Println(max)
}
