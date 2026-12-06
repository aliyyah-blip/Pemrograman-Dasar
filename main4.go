package main

import "fmt"

// Variabel di luar fungsi main
var versi = "1.0.0"

func main() {
	// 1. Deklarasi menggunakan var
	var nama string = "Aliyyah"
	var umur int = 19

	fmt.Println("Nama:", nama)
	fmt.Println("Umur:", umur)

	// 2. Deklarasi tanpa tipe data (Type Inference)
	var kota = "Polewali"
	fmt.Println("Kota:", kota)

	// 3. Short Declaration
	jurusan := "Sistem Informasi"
	nilai := 90

	fmt.Println("Jurusan:", jurusan)
	fmt.Println("Nilai:", nilai)

	// 4. Multiple Declaration
	var a, b, c int = 1, 2, 3
	fmt.Println("Nilai A:", a)
	fmt.Println("Nilai B:", b)
	fmt.Println("Nilai C:", c)

	// Multiple Declaration tanpa tipe data
	x, y, z := "A", "B", "C"
	fmt.Println("X:", x)
	fmt.Println("Y:", y)
	fmt.Println("Z:", z)

	// 5. Mengganti Nilai Variabel
	var jumlah int = 10
	fmt.Println("Jumlah Awal:", jumlah)

	jumlah = 15
	fmt.Println("Jumlah Setelah Diubah:", jumlah)

	// 6. Variabel di Luar Fungsi
	fmt.Println("Versi Program:", versi)
}
