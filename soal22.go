package main

import "fmt"

func main() {
	var a, b, c, i int
	var set int
	var total float64
	var rataWPM float64
	var High1, High2, High3, TotalHigh bool
	var stop bool

	i = 0
	total = 0
	stop = false

	for !stop {
		fmt.Scan(&a, &b, &c)

		i = i + 1
		set = a + b + c
		total = total + float64(set)

		High1 = (a >= 90)
		High2 = (b >= 90)
		High3 = (c >= 90)
		TotalHigh = (set >= 210)

		if High1 || High2 || High3 || TotalHigh {
			stop = true
		}
	}

	rataWPM = total / (3.0 * float64(i))

	fmt.Printf("Total set: %d (rata-rata: %.2f WPM)\n", i, rataWPM)
}
