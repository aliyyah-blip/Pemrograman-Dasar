package main

import "fmt"

func main() {
	// 1. Struktur Kondisional (if, else if, else)
	nilai := 85

	fmt.Println("Struktur Kondisional")
	if nilai >= 90 {
		fmt.Println("Nilai A")
	} else if nilai >= 80 {
		fmt.Println("Nilai B")
	} else {
		fmt.Println("Nilai C atau di bawahnya")
	}

	// 2. Struktur Pemilihan (switch)
	hari := "Senin"

	fmt.Println("\nStruktur Switch")
	switch hari {
	case "Senin":
		fmt.Println("Awal minggu")
	case "Sabtu", "Minggu":
		fmt.Println("Weekend!")
	default:
		fmt.Println("Hari biasa")
	}

	// 3. Perulangan for standar
	fmt.Println("\nPerulangan For")
	for i := 0; i < 5; i++ {
		fmt.Println(i)
	}

	// 4. Perulangan tanpa kondisi
	fmt.Println("\nPerulangan Tanpa Kondisi")
	for {
		fmt.Println("Terus jalan...")
		break
	}

	// 5. Perulangan dengan range
	angka := []int{1, 2, 3, 4}

	fmt.Println("\nPerulangan Range")
	for index, value := range angka {
		fmt.Println(index, value)
	}

	// 6. Range hanya menampilkan nilai
	fmt.Println("\nRange Nilai Saja")
	for _, value := range angka {
		fmt.Println(value)
	}
}
