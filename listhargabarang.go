package main
import "fmt"

type Barang struct {
    Nama  string
    Harga int
}

// Ini fungsi yang menerima slice dari struct
func tampilkanBarangMahal(list []Barang, minimal int) {
    for _, b := range list {
        if b.Harga > minimal {
            fmt.Println("Barang Mahal:", b.Nama)
        }
    }
}

func main() {
    // Array/Slice dari Bentukan Data
    daftarBelanja := []Barang{
        {Nama: "Mouse", Harga: 150000},
        {Nama: "Laptop", Harga: 10000000},
    }

    tampilkanBarangMahal(daftarBelanja, 500000)
}