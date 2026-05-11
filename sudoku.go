package main
import "fmt"

func validSolution(x int) bool {
    /*
     * IS: Terdefinisi integer positif x sebagai representasi dari solusi sudoku.
     * FS: Return true apabila solusi sudoku tersebut valid.
     */
    var i int
    var nDigit [10]int
    
    for x != 0 {
        nDigit[x % 10] = nDigit[x % 10] + 1
        x = x / 10
    }
    
    if nDigit[0] > 0 {
        return false
    }
    
    for i = 1; i <= 9; i++ {
        if nDigit[i] > 1 {
            return false
        }
    }
    
    return true
}


func main() {
    var x int
    fmt.Scan(&x)
    fmt.Println(validSolution(x))
}