package main

import "fmt"

// 1. Fungsi sederhana tanpa parameter
func sapa() {
	fmt.Println("Halo dari fungsi!")
}

// 2. Fungsi dengan parameter
func halo(nama string) {
	fmt.Println("Halo", nama)
}

// 3. Fungsi dengan beberapa parameter
func tambah(a, b int) {
	fmt.Println("Hasil penjumlahan:", a+b)
}

// 4. Fungsi dengan return value
func kali(a, b int) int {
	return a * b
}

// 5. Fungsi dengan multiple return value
func hitung(a, b int) (int, int) {
	return a + b, a * b
}

// 6. Fungsi dengan return bernama
func bagi(a, b int) (hasil int) {
	hasil = a / b
	return
}

func main() {
	// Memanggil fungsi sederhana
	sapa()

	// Memanggil fungsi dengan parameter
	halo("Golang")

	// Memanggil fungsi tambah
	tambah(5, 3)

	// Menggunakan return value
	hasil := kali(3, 4)
	fmt.Println("Hasil perkalian:", hasil)

	// Menggunakan multiple return value
	jumlah, perkalian := hitung(2, 5)
	fmt.Println("Jumlah:", jumlah)
	fmt.Println("Perkalian:", perkalian)

	// Menggunakan return bernama
	hasilBagi := bagi(10, 2)
	fmt.Println("Hasil pembagian:", hasilBagi)

	// 7. Fungsi di dalam variabel
	f := func(nama string) {
		fmt.Println("Hai", nama)
	}
	f("Golang")
}
