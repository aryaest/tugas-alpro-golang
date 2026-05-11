package main

import "fmt"

const NMAX int = 100

type Student struct {
	nim, name string
	grade	  float64
}

type TabStudent [NMAX]Student

func inputDataStudents(students *TabStudent, n *int) {
	/**
	 * I.S : array kosong bertipe Student dan n bilangan bulat
	 * F.S : array yang berisi data dari user dan n yang menyatakan banyak data
	 */
	var temp_nim string
	
	*n = 0
	fmt.Scan(&temp_nim)
	
	for temp_nim != "STOP" && *n < NMAX {
		students[*n].nim = temp_nim
		fmt.Scan(&students[*n].name, &students[*n].grade)
		fmt.Scan(&temp_nim)
		*n = *n + 1
	}
}

func showDuplicateData(students TabStudent, n int) {
	/**
	 * I.S : array yang berisi data Student dan n bilangan bulat
	 * F.S : menampilkan data yang terduplikat
	 */
	var i, j, n_duplicate int
	
	for i = 0; i < n; i++ {
		n_duplicate = 0		
		if students[i].nim != "*" {
			for j = i+1; j < n; j++ {
				if students[i].nim == students[j].nim {
					n_duplicate = n_duplicate + 1
					students[j].nim = "*"
				}
			}
			if n_duplicate > 1 {
				fmt.Println(students[i].nim, students[i].name, students[i].grade)
			}
		}
	}
}

func main() {
	var n int
	var students TabStudent

	inputDataStudents(&students, &n)
	showDuplicateData(students, n)
}