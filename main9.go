package main

import "fmt"

// Fungsi tanpa pointer
func ubahBiasa(x int) {
	x = 100
}

// Fungsi menggunakan pointer
func ubahPointer(x *int) {
	*x = 100
}

func main() {

	// 1. Deklarasi dan penggunaan pointer
	var angka int = 10
	var ptr *int = &angka

	fmt.Println("Nilai angka:", angka)
	fmt.Println("Alamat angka:", &angka)
	fmt.Println("Pointer ptr:", ptr)

	// 2. Mengakses nilai dari pointer
	fmt.Println("Nilai melalui pointer:", *ptr)

	// 3. Pointer dan fungsi tanpa pointer
	a := 10
	ubahBiasa(a)
	fmt.Println("Tanpa pointer:", a)

	// 4. Pointer dan fungsi dengan pointer
	b := 10
	ubahPointer(&b)
	fmt.Println("Dengan pointer:", b)

	// 5. Pointer menggunakan new
	angkaBaru := new(int)
	*angkaBaru = 50

	fmt.Println("Nilai pointer new:", *angkaBaru)
}
