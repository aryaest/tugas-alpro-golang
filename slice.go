package main

import "fmt"

func main() {
	var slice, length, capacity, append, len, cap string
	fmt.Scan(&slice, &length, &capacity, &append, &len, &cap)
	slice = (123456)
	fmt.Printf("slice = %v\n", slice)
	fmt.Printf("length = %d\n", len(slice))
	fmt.Printf("capacity = %d\n", cap(slice))

	slice = append(slice, 20, 21)
	fmt.Printf("slice = %v\n", slice)
	fmt.Printf("length = %d\n", len(slice))
	fmt.Printf("capacity = %d\n", cap(slice))

}
