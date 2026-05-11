package main

import "fmt"

func main() {
	var bilangan, max, min int
	fmt.Scan(&bilangan)
	max = bilangan
	min = bilangan
	fmt.Scan(&bilangan)
	for bilangan != 0 {
		if bilangan > max {
			max = bilangan
		}
		if bilangan < min {
			min = bilangan
		}
		fmt.Scan(&bilangan)
	}
	fmt.Println(max, min)
}
 