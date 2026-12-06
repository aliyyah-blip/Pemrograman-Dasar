package main

import "fmt"

func main() {

	// 1. ARRAY
	fmt.Println("=== ARRAY ===")

	angka := [5]int{10, 20, 30, 40, 50}

	fmt.Println("Isi Array:", angka)
	fmt.Println("Elemen pertama:", angka[0])
	fmt.Println("Elemen kedua:", angka[1])

	// 2. SLICE
	fmt.Println("\n=== SLICE ===")

	nilai := []int{10, 20, 30}

	fmt.Println("Isi Slice:", nilai)
	fmt.Println("Elemen pertama:", nilai[0])

	// Menambahkan elemen
	nilai = append(nilai, 40)

	fmt.Println("Setelah ditambah:", nilai)

	// Slice dari Array
	arr := [5]int{1, 2, 3, 4, 5}
	slice := arr[1:4]

	fmt.Println("Slice dari Array:", slice)

	// 3. MAP
	fmt.Println("\n=== MAP ===")

	nama := map[string]int{
		"Andi":  90,
		"Budi":  85,
		"Citra": 88,
	}

	fmt.Println("Nilai Andi:", nama["Andi"])

	// Menambahkan data
	nama["Dina"] = 95

	fmt.Println("Setelah ditambah:", nama)

	// Menghapus data
	delete(nama, "Budi")

	fmt.Println("Setelah dihapus:", nama)

	// Mengecek key
	val, ok := nama["Dina"]

	if ok {
		fmt.Println("Data Dina ditemukan:", val)
	} else {
		fmt.Println("Data tidak ditemukan")
	}

	// 4. PERBANDINGAN
	fmt.Println("\n=== PERBANDINGAN ===")
	fmt.Println("Array: Ukuran tetap")
	fmt.Println("Slice: Ukuran dinamis")
	fmt.Println("Map: Menyimpan pasangan key-value")
}
