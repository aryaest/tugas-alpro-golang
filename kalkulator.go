package main

import "fmt"

func main() {
	var bil, in, tot int
	fmt.Scan(&bil)
	tot = 0
	for tot < bil {
		fmt.Scan(&in)
		tot = tot + in
		fmt.Print(in, " ")
	}
	fmt.Print("\n")
	fmt.Println(tot)
}
