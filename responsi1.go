package main

import "fmt"

func main() {
	var x, n, d int
	var found bool
	fmt.Scan(&x, &n)
	for n > 0 && found != true {
		d = n % 10
		if d == x {
			found = true
		}
		n = n / 10
	}
	fmt.Println(found)

}
