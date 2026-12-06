package main

import "fmt"

func main() {
	// 1. Tipe Data Integer
	var usia int = 25
	fmt.Println("Usia:", usia)

	// 2. Tipe Data Float
	var tinggi float32 = 175.5
	fmt.Println("Tinggi:", tinggi)

	// 3. Tipe Data String
	var nama string = "Golang"
	fmt.Println("Nama:", nama)

	// String Multi-Baris
	pesan := `Halo,
Ini adalah contoh teks
dengan banyak baris.`
	fmt.Println(pesan)

	// 4. Tipe Data Boolean
	var aktif bool = true
	fmt.Println("Status Aktif:", aktif)

	// 5. Deklarasi Tanpa Tipe Data
	namaBelajar := "Belajar Golang"
	umur := 20
	lulus := true

	fmt.Println("Nama Belajar:", namaBelajar)
	fmt.Println("Umur:", umur)
	fmt.Println("Lulus:", lulus)

	// 6. Zero Value
	var angka int
	var desimal float64
	var status bool
	var teks string

	fmt.Println("Zero Value Integer:", angka)
	fmt.Println("Zero Value Float:", desimal)
	fmt.Println("Zero Value Boolean:", status)
	fmt.Println("Zero Value String:", teks)

	// 7. Konversi Tipe Data
	var x int = 10
	var y float64 = float64(x)

	fmt.Println("Nilai X:", x)
	fmt.Println("Hasil Konversi Y:", y)
}
