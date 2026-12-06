package main

import "fmt"

// Konstanta
const phi = 3.14
const aplikasi = "Belajar Golang"

// Konstanta tanpa tipe dan dengan tipe
const angka = 10
const umur int = 19

// Grup konstanta
const (
	satu = 1
	dua  = 2
	tiga = 3
)

// Konstanta menggunakan iota
const (
	A = iota
	B
	C
)

func main() {
	fmt.Println("=== BELAJAR KONSTANTA GOLANG ===")

	fmt.Println("Nilai Phi:", phi)
	fmt.Println("Nama Aplikasi:", aplikasi)

	fmt.Println("Angka:", angka)
	fmt.Println("Umur:", umur)

	fmt.Println("\n=== GRUP KONSTANTA ===")
	fmt.Println("Satu:", satu)
	fmt.Println("Dua:", dua)
	fmt.Println("Tiga:", tiga)

	fmt.Println("\n=== KONSTANTA IOTA ===")
	fmt.Println("A:", A)
	fmt.Println("B:", B)
	fmt.Println("C:", C)

	fmt.Println("\nKonstanta tidak dapat diubah selama program berjalan.")
}
